package main

import (
	"context"
	"fmt"
	"time"

	"example.com/milvus/fake"
	"github.com/milvus-io/milvus-proto/go-api/v3/milvuspb"
	"github.com/milvus-io/milvus/client/v3/entity"
	"github.com/milvus-io/milvus/client/v3/milvusclient"
)

func main() {
	srv, addr, stop := fake.Start()
	defer stop()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cli, err := milvusclient.New(ctx, &milvusclient.ClientConfig{Address: addr})
	if err != nil {
		panic(err)
	}
	defer cli.Close(ctx)

	for _, m := range []entity.MetricType{entity.COSINE, entity.L2} {
		name := "docs_" + string(m)
		opt := milvusclient.SimpleCreateCollectionOptions(name, 3).WithMetricType(m)
		if err := cli.CreateCollection(ctx, opt); err != nil {
			panic(err)
		}
	}

	for _, msg := range srv.Requests("CreateIndex") {
		req := msg.(*milvuspb.CreateIndexRequest)
		fmt.Printf("CreateIndex on %s: field=%q extra_params=%v\n", req.GetCollectionName(), req.GetFieldName(), req.GetExtraParams())
	}

	// And a search, to see whether a metric is named there.
	q := []entity.Vector{entity.FloatVector{1, 0, 0}}
	if _, err := cli.Search(ctx, milvusclient.NewSearchOption("docs_L2", 3, q)); err != nil {
		panic(err)
	}
	req := srv.Requests("Search")[0].(*milvuspb.SearchRequest)
	for _, kv := range req.GetSearchParams() {
		if kv.GetKey() == "metric_type" {
			fmt.Printf("Search sent metric_type=%q\n", kv.GetValue())
		}
	}
}
