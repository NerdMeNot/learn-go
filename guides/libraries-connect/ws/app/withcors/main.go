// The same service on port 8081, with CORS in front of it for one origin.
package main

import (
	"context"
	"log"
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	connectcors "connectrpc.com/cors"
	"github.com/rs/cors"

	parcelv1 "example.com/parcels/gen/parcel/v1"
	"example.com/parcels/gen/parcel/v1/parcelv1connect"
)

type tracker struct{}

func (tracker) Track(ctx context.Context, req *parcelv1.TrackRequest) (*parcelv1.TrackResponse, error) {
	return &parcelv1.TrackResponse{Status: "out for delivery", StopsAway: 4}, nil
}

func main() {
	rpc := connect.NewServer()
	parcelv1connect.RegisterParcelServiceHandler(rpc, tracker{})

	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpc)

	handler := cors.New(cors.Options{
		AllowedOrigins: []string{"http://localhost:3000"},
		AllowedMethods: connectcors.AllowedMethods(),
		AllowedHeaders: connectcors.AllowedHeaders(),
		ExposedHeaders: connectcors.ExposedHeaders(),
	}).Handler(mux)

	log.Println("listening on localhost:8081, with CORS")
	log.Fatal(http.ListenAndServe("localhost:8081", handler))
}
