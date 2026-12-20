// Package fake is a stand-in for a Milvus server. It is not Milvus.
//
// It answers the dozen gRPC calls the programs on this page make, keeps rows in
// memory and ranks them by cosine similarity with a plain loop. What it is good
// for: seeing exactly which calls the Go client sends, what is in them, and how
// the client reads an answer. What it can't tell you: anything about how Milvus
// stores, indexes, loads or ranks real data.
package fake

import (
	"context"
	"math"
	"net"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/milvus-io/milvus-proto/go-api/v3/commonpb"
	"github.com/milvus-io/milvus-proto/go-api/v3/milvuspb"
	"github.com/milvus-io/milvus-proto/go-api/v3/schemapb"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
)

type row struct {
	id    int64
	title string
	vec   []float32
}

// Server is the stand-in. Set the exported fields before the client connects.
type Server struct {
	milvuspb.UnimplementedMilvusServiceServer
	milvuspb.UnimplementedClientTelemetryServiceServer

	// IndexFails makes DescribeIndex report that building the index failed.
	IndexFails bool
	// BadSearch makes Search answer with a response the client can't read.
	BadSearch bool

	mu       sync.Mutex
	calls    []string
	requests map[string][]proto.Message
	schemas  map[string]*schemapb.CollectionSchema
	rows     map[string][]row
	nextID   int64
}

// Start listens on a free local port and serves until stop is called.
func Start() (srv *Server, addr string, stop func()) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	srv = &Server{
		requests: map[string][]proto.Message{},
		schemas:  map[string]*schemapb.CollectionSchema{},
		rows:     map[string][]row{},
		nextID:   1,
	}
	g := grpc.NewServer(grpc.UnaryInterceptor(srv.record))
	milvuspb.RegisterMilvusServiceServer(g, srv)
	milvuspb.RegisterClientTelemetryServiceServer(g, srv)
	go g.Serve(lis)
	return srv, lis.Addr().String(), g.Stop
}

func (s *Server) record(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	name := info.FullMethod[strings.LastIndex(info.FullMethod, "/")+1:]
	s.mu.Lock()
	s.calls = append(s.calls, name)
	s.requests[name] = append(s.requests[name], req.(proto.Message))
	s.mu.Unlock()
	return next(ctx, req)
}

// Calls lists the names of the calls received so far, in order, leaving out the
// ones named in skip.
func (s *Server) Calls(skip ...string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, c := range s.calls {
		keep := true
		for _, k := range skip {
			keep = keep && c != k
		}
		if keep {
			out = append(out, c)
		}
	}
	return out
}

// Requests returns every request received for one call.
func (s *Server) Requests(name string) []proto.Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]proto.Message(nil), s.requests[name]...)
}

// WaitFor blocks until the named call has arrived, or two seconds pass.
func (s *Server) WaitFor(name string) {
	for i := 0; i < 200; i++ {
		if len(s.Requests(name)) > 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}

var ok = &commonpb.Status{}

func (s *Server) Connect(context.Context, *milvuspb.ConnectRequest) (*milvuspb.ConnectResponse, error) {
	return &milvuspb.ConnectResponse{Status: ok, Identifier: 1}, nil
}

func (s *Server) ClientHeartbeat(context.Context, *milvuspb.ClientHeartbeatRequest) (*milvuspb.ClientHeartbeatResponse, error) {
	return &milvuspb.ClientHeartbeatResponse{Status: ok}, nil
}

func (s *Server) CreateCollection(_ context.Context, req *milvuspb.CreateCollectionRequest) (*commonpb.Status, error) {
	schema := &schemapb.CollectionSchema{}
	if err := proto.Unmarshal(req.GetSchema(), schema); err != nil {
		return nil, err
	}
	for i, f := range schema.Fields {
		f.FieldID = int64(100 + i)
	}
	s.mu.Lock()
	s.schemas[req.GetCollectionName()] = schema
	s.mu.Unlock()
	return ok, nil
}

func (s *Server) DescribeCollection(_ context.Context, req *milvuspb.DescribeCollectionRequest) (*milvuspb.DescribeCollectionResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	schema, found := s.schemas[req.GetCollectionName()]
	if !found {
		return &milvuspb.DescribeCollectionResponse{Status: &commonpb.Status{Code: 100, Reason: "collection not found"}}, nil
	}
	return &milvuspb.DescribeCollectionResponse{
		Status:         ok,
		Schema:         schema,
		CollectionID:   1,
		CollectionName: req.GetCollectionName(),
		ShardsNum:      1,
	}, nil
}

func (s *Server) CreateIndex(context.Context, *milvuspb.CreateIndexRequest) (*commonpb.Status, error) {
	return ok, nil
}

func (s *Server) DescribeIndex(_ context.Context, req *milvuspb.DescribeIndexRequest) (*milvuspb.DescribeIndexResponse, error) {
	d := &milvuspb.IndexDescription{FieldName: req.GetFieldName(), State: commonpb.IndexState_Finished}
	if s.IndexFails {
		d.State = commonpb.IndexState_Failed
		d.IndexStateFailReason = "stand-in says the build failed"
	}
	return &milvuspb.DescribeIndexResponse{Status: ok, IndexDescriptions: []*milvuspb.IndexDescription{d}}, nil
}

func (s *Server) LoadCollection(context.Context, *milvuspb.LoadCollectionRequest) (*commonpb.Status, error) {
	return ok, nil
}

func (s *Server) GetLoadingProgress(context.Context, *milvuspb.GetLoadingProgressRequest) (*milvuspb.GetLoadingProgressResponse, error) {
	return &milvuspb.GetLoadingProgressResponse{Status: ok, Progress: 100}, nil
}

func (s *Server) Insert(_ context.Context, req *milvuspb.InsertRequest) (*milvuspb.MutationResult, error) {
	var titles []string
	var flat []float32
	var dim int
	for _, fd := range req.GetFieldsData() {
		switch fd.GetType() {
		case schemapb.DataType_VarChar:
			titles = fd.GetScalars().GetStringData().GetData()
		case schemapb.DataType_FloatVector:
			dim = int(fd.GetVectors().GetDim())
			flat = fd.GetVectors().GetFloatVector().GetData()
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var ids []int64
	for i := 0; i < int(req.GetNumRows()); i++ {
		r := row{id: s.nextID}
		s.nextID++
		if i < len(titles) {
			r.title = titles[i]
		}
		if dim > 0 && (i+1)*dim <= len(flat) {
			r.vec = flat[i*dim : (i+1)*dim]
		}
		s.rows[req.GetCollectionName()] = append(s.rows[req.GetCollectionName()], r)
		ids = append(ids, r.id)
	}
	return &milvuspb.MutationResult{
		Status:    ok,
		InsertCnt: int64(len(ids)),
		IDs:       &schemapb.IDs{IdField: &schemapb.IDs_IntId{IntId: &schemapb.LongArray{Data: ids}}},
	}, nil
}

func (s *Server) Search(_ context.Context, req *milvuspb.SearchRequest) (*milvuspb.SearchResults, error) {
	if s.BadSearch {
		return &milvuspb.SearchResults{Status: ok, Results: &schemapb.SearchResultData{NumQueries: 1}}, nil
	}
	var limit int
	for _, kv := range req.GetSearchParams() {
		if kv.GetKey() == "topk" {
			limit = atoi(kv.GetValue())
		}
	}
	group := &commonpb.PlaceholderGroup{}
	if err := proto.Unmarshal(req.GetPlaceholderGroup(), group); err != nil {
		return nil, err
	}
	query := bytesToFloats(group.GetPlaceholders()[0].GetValues()[0])

	s.mu.Lock()
	defer s.mu.Unlock()
	type hit struct {
		r     row
		score float32
	}
	var hits []hit
	for _, r := range s.rows[req.GetCollectionName()] {
		hits = append(hits, hit{r, cosine(query, r.vec)})
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	if len(hits) > limit {
		hits = hits[:limit]
	}

	res := &schemapb.SearchResultData{NumQueries: 1, TopK: int64(limit), Topks: []int64{int64(len(hits))}}
	var ids []int64
	var titles []string
	for _, h := range hits {
		ids = append(ids, h.r.id)
		titles = append(titles, h.r.title)
		res.Scores = append(res.Scores, h.score)
	}
	res.Ids = &schemapb.IDs{IdField: &schemapb.IDs_IntId{IntId: &schemapb.LongArray{Data: ids}}}
	for _, name := range req.GetOutputFields() {
		if name == "title" {
			res.FieldsData = append(res.FieldsData, &schemapb.FieldData{
				Type: schemapb.DataType_VarChar, FieldName: "title",
				Field: &schemapb.FieldData_Scalars{Scalars: &schemapb.ScalarField{
					Data: &schemapb.ScalarField_StringData{StringData: &schemapb.StringArray{Data: titles}},
				}},
			})
		}
	}
	return &milvuspb.SearchResults{Status: ok, Results: res}, nil
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

func bytesToFloats(b []byte) []float32 {
	out := make([]float32, len(b)/4)
	for i := range out {
		bits := uint32(b[4*i]) | uint32(b[4*i+1])<<8 | uint32(b[4*i+2])<<16 | uint32(b[4*i+3])<<24
		out[i] = math.Float32frombits(bits)
	}
	return out
}

func cosine(a, b []float32) float32 {
	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i] * b[i])
		na += float64(a[i] * a[i])
		nb += float64(b[i] * b[i])
	}
	return float32(dot / (math.Sqrt(na) * math.Sqrt(nb)))
}
