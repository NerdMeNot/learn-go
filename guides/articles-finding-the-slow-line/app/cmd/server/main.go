package main

import (
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"runtime"

	"example.com/shop"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	size := flag.Int("products", 5000, "catalogue size")
	flag.Parse()

	// Off by default: record every mutex contention and blocking event, so
	// /debug/pprof/mutex and /debug/pprof/block have something to show.
	runtime.SetMutexProfileFraction(1)

	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Error("listen", "err", err)
		os.Exit(1)
	}
	log.Info("listening", "addr", ln.Addr().String(), "products", *size)
	http.Serve(ln, shop.NewServer(shop.NewStore(*size), log))
}
