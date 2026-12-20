package main

import (
	"context"
	"fmt"
	"net"
	"time"

	"example.com/notes/kitex_gen/notes"
	"example.com/notes/kitex_gen/notes/noteservice"
	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/kerrors"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/cloudwego/kitex/pkg/transmeta"
	"github.com/cloudwego/kitex/server"
	"github.com/cloudwego/kitex/transport"
)

type handler struct{}

// Every note is missing, and we say so with a status code.
func (*handler) Get(ctx context.Context, req *notes.GetRequest) (*notes.Note, error) {
	return nil, kerrors.NewBizStatusError(404, "no such note")
}

func serve(port int, opts ...server.Option) {
	addr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port}
	opts = append(opts, server.WithServiceAddr(addr))
	go noteservice.NewServer(&handler{}, opts...).Run()
}

func get(label, addr string, opts ...client.Option) {
	opts = append(opts, client.WithHostPorts(addr), client.WithRPCTimeout(time.Second))
	cli := noteservice.MustNewClient("notes", opts...)
	note, err := cli.Get(context.Background(), &notes.GetRequest{Id: 7})
	fmt.Printf("%s\n  note=%v err=%v\n", label, note, err)
}

func main() {
	klog.SetLevel(klog.LevelError)
	serve(8001) // a server with no extra options
	serve(8002, server.WithMetaHandler(transmeta.ServerTTHeaderHandler))
	time.Sleep(500 * time.Millisecond)

	ttheader := []client.Option{
		client.WithTransportProtocol(transport.TTHeader),
		client.WithMetaHandler(transmeta.ClientTTHeaderHandler),
	}
	get("plain client, plain server:", "127.0.0.1:8001")
	get("plain client, TTHeader server:", "127.0.0.1:8002")
	get("TTHeader client, plain server:", "127.0.0.1:8001", ttheader...)
	get("TTHeader on both ends:", "127.0.0.1:8002", ttheader...)
}
