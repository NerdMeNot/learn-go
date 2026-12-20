package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"example.com/deploy/app"
)

func main() {
	app.Start()

	ln, err := listen()
	if err != nil {
		log.Fatal(err)
	}
	app.Ready()

	http.HandleFunc("POST /buy", app.Buy)
	srv := &http.Server{}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGHUP, syscall.SIGTERM)
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		if <-signals == syscall.SIGHUP {
			log.Println("got SIGHUP. starting the new version and handing it my socket")
			if err := startNewVersion(ln); err != nil {
				log.Println(err)
			}
		}
		log.Println("finishing the requests I have...")
		srv.Shutdown(context.Background())
		log.Println("all finished. bye!")
	}()

	srv.Serve(ln)
	<-finished
}

// listen uses the socket we were handed, if we were handed one.
func listen() (net.Listener, error) {
	if os.Getenv("INHERITED") == "" {
		return net.Listen("tcp", ":8080")
	}
	f := os.NewFile(3, "socket from the old server")
	defer f.Close() // FileListener makes its own copy
	return net.FileListener(f)
}

func startNewVersion(ln net.Listener) error {
	socket, err := ln.(*net.TCPListener).File()
	if err != nil {
		return err
	}
	defer socket.Close()

	cmd := exec.Command("./server")
	cmd.Env = append(os.Environ(), "INHERITED=1")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.ExtraFiles = []*os.File{socket} // it'll find this as file number 3
	return cmd.Start()
}
