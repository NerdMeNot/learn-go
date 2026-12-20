// A parcel tracker: one Connect handler on an ordinary net/http server.
package main

import (
	"context"
	"log"
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"

	parcelv1 "example.com/parcels/gen/parcel/v1"
	"example.com/parcels/gen/parcel/v1/parcelv1connect"
)

type tracker struct{}

func (tracker) Track(ctx context.Context, req *parcelv1.TrackRequest) (*parcelv1.TrackResponse, error) {
	if req.GetId() != "PX-1042" {
		return nil, connect.NewError(connect.CodeNotFound, "no parcel called "+req.GetId())
	}
	return &parcelv1.TrackResponse{Status: "out for delivery", StopsAway: 4}, nil
}

func main() {
	rpc := connect.NewServer()
	parcelv1connect.RegisterParcelServiceHandler(rpc, tracker{})

	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpc)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/index.html")
	})

	server := &http.Server{Addr: "localhost:8080", Handler: mux, Protocols: new(http.Protocols)}
	server.Protocols.SetHTTP1(true)
	server.Protocols.SetUnencryptedHTTP2(true) // gRPC clients need HTTP/2

	log.Println("listening on localhost:8080")
	log.Fatal(server.ListenAndServe())
}
