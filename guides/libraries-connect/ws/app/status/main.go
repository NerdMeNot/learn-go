// Ask for a parcel that doesn't exist, over four protocols, and compare what an
// ordinary HTTP middleware sees with what a Connect interceptor sees.
package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"

	parcelv1 "example.com/parcels/gen/parcel/v1"
	"example.com/parcels/gen/parcel/v1/parcelv1connect"
)

type tracker struct{}

func (tracker) Track(ctx context.Context, req *parcelv1.TrackRequest) (*parcelv1.TrackResponse, error) {
	return nil, connect.NewError(connect.CodeNotFound, "no parcel called "+req.GetId())
}

// recorder remembers the status code, like the one in any logging middleware.
type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func (r *recorder) Flush() { http.NewResponseController(r.ResponseWriter).Flush() }

func main() {
	statuses := make(chan int, 1)
	codes := make(chan connect.Code, 1)

	watch := func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			err := next(ctx, spec, stream)
			codes <- connect.CodeOf(err)
			return err
		}
	}

	rpc := connect.NewServer(watch)
	parcelv1connect.RegisterParcelServiceHandler(rpc, tracker{})
	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpc)

	logged := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &recorder{ResponseWriter: w, status: 200}
		mux.ServeHTTP(rec, r)
		statuses <- rec.status
	})

	server := httptest.NewUnstartedServer(logged)
	server.Config.Protocols = new(http.Protocols)
	server.Config.Protocols.SetHTTP1(true)
	server.Config.Protocols.SetUnencryptedHTTP2(true)
	server.Start()
	defer server.Close()

	h2c := &http.Client{Transport: &http.Transport{Protocols: new(http.Protocols)}}
	h2c.Transport.(*http.Transport).Protocols.SetUnencryptedHTTP2(true)

	callers := []struct {
		name    string
		client  *http.Client
		options []connecthttp.Option
	}{
		{"Connect, protobuf", http.DefaultClient, nil},
		{"Connect, JSON", http.DefaultClient, []connecthttp.Option{connecthttp.WithProtoJSON()}},
		{"gRPC-Web", http.DefaultClient, []connecthttp.Option{connecthttp.WithGRPCWeb()}},
		{"gRPC", h2c, []connecthttp.Option{connecthttp.WithGRPC()}},
	}

	fmt.Printf("%-19s %-12s %-22s %s\n", "protocol", "caller got", "HTTP middleware saw", "interceptor saw")
	for _, c := range callers {
		transport := connecthttp.NewTransport(c.client, server.URL, c.options...)
		client := parcelv1connect.NewParcelServiceClient(connect.NewClient(transport))
		_, err := client.Track(context.Background(), &parcelv1.TrackRequest{Id: "PX-9999"})
		fmt.Printf("%-19s %-12v %-22d %v\n", c.name, connect.CodeOf(err), <-statuses, <-codes)
	}
}
