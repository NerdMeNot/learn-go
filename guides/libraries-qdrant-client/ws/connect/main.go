package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/qdrant/go-client/qdrant"
	"google.golang.org/grpc/status"
)

func try(label string, cfg *qdrant.Config) {
	start := time.Now()
	client, err := qdrant.NewClient(cfg)
	fmt.Printf("%s: NewClient returned error = %v after about %v\n", label, err, time.Since(start).Round(time.Second))

	// The check you want at startup: one real call, with a deadline.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err = client.HealthCheck(ctx)
	fmt.Printf("%s: HealthCheck fails with %v\n\n", label, status.Code(err))
}

func main() {
	// The client logs through slog's default logger. This one leaves out the
	// timestamp, so the output is easier to read.
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	})))

	try("nothing listening on 6335", &qdrant.Config{Host: "127.0.0.1", Port: 6335})
	try("Qdrant's REST port, 6333", &qdrant.Config{Host: "127.0.0.1", Port: 6333})

	// A stand-in for a server that accepts the connection and never says a
	// word, which is what a firewall that swallows packets looks like.
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	go func() {
		for {
			conn, err := lis.Accept()
			if err != nil {
				return
			}
			_ = conn // keep it open, say nothing
		}
	}()
	port := lis.Addr().(*net.TCPAddr).Port
	quiet := slog.New(slog.DiscardHandler) // the same warning, which we've already seen twice

	try("a server that never answers", &qdrant.Config{Host: "127.0.0.1", Port: port, Logger: quiet})
	try("the same, with VersionCheckTimeout: 2s", &qdrant.Config{
		Host: "127.0.0.1", Port: port, Logger: quiet, VersionCheckTimeout: 2 * time.Second,
	})
}
