package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"example.com/notes/kitex_gen/notes"
	"example.com/notes/kitex_gen/notes/noteservice"
	"github.com/cloudwego/kitex/server"
)

type handler struct{}

func (handler) Get(ctx context.Context, req *notes.GetRequest) (*notes.Note, error) {
	if req.Id != 1 {
		return nil, fmt.Errorf("no note %d", req.Id)
	}
	return &notes.Note{Id: 1, Text: "buy milk"}, nil
}

func main() {
	addr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 8888}
	svr := noteservice.NewServer(&handler{}, server.WithServiceAddr(addr))
	log.Fatal(svr.Run())
}
