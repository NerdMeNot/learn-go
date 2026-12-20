// A parcel that is zero stops away, asked for twice: once from Connect as it comes,
// once from Connect with a JSON codec that writes out zero values.
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/connect/v2/connectproto"

	parcelv1 "example.com/parcels/gen/parcel/v1"
	"example.com/parcels/gen/parcel/v1/parcelv1connect"
)

type tracker struct{}

func (tracker) Track(ctx context.Context, req *parcelv1.TrackRequest) (*parcelv1.TrackResponse, error) {
	return &parcelv1.TrackResponse{Status: "at your door", StopsAway: 0}, nil
}

func ask(label string, options ...connecthttp.Option) {
	rpc := connect.NewServer()
	parcelv1connect.RegisterParcelServiceHandler(rpc, tracker{})
	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpc, options...)
	server := httptest.NewServer(mux)
	defer server.Close()

	res, err := http.Post(server.URL+parcelv1connect.ParcelServiceTrackProcedure,
		"application/json", strings.NewReader(`{"id": "PX-1042"}`))
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	fmt.Printf("%-24s %s\n", label, body)
}

func main() {
	fmt.Printf("the handler returns      Status: %q, StopsAway: 0\n\n", "at your door")
	ask("as it comes")

	json := connectproto.NewJSONCodec()
	json.MarshalOptions.EmitDefaultValues = true
	ask("with EmitDefaultValues", connecthttp.WithCodecs(connectproto.NewBinaryCodec(), json))
}
