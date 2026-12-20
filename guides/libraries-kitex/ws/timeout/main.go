package main

import (
	"context"
	"fmt"
	"net"
	"time"

	"example.com/notes/kitex_gen/notes"
	"example.com/notes/kitex_gen/notes/noteservice"
	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/cloudwego/kitex/server"
)

type handler struct{}

// A handler having a very bad day.
func (handler) Get(ctx context.Context, req *notes.GetRequest) (*notes.Note, error) {
	time.Sleep(3 * time.Second)
	return &notes.Note{Id: req.Id, Text: "sorry I'm late"}, nil
}

func get(label string, ctx context.Context, opts ...client.Option) {
	opts = append(opts, client.WithHostPorts("127.0.0.1:8888"))
	cli := noteservice.MustNewClient("notes", opts...)
	start := time.Now()
	_, err := cli.Get(ctx, &notes.GetRequest{Id: 1})
	waited := time.Since(start).Round(500 * time.Millisecond)
	fmt.Printf("%s: waited %v, timed out: %t\n", label, waited, err != nil)
}

func main() {
	klog.SetLevel(klog.LevelError)
	addr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 8888}
	svr := noteservice.NewServer(&handler{}, server.WithServiceAddr(addr))
	go svr.Run()
	time.Sleep(500 * time.Millisecond)

	get("no timeout set", context.Background())
	get("WithRPCTimeout(500ms)", context.Background(),
		client.WithRPCTimeout(500*time.Millisecond))

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	get("context with 500ms", ctx)
}
