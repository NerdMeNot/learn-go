package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

// serve starts a server whose handler takes 200ms, cancels root while a
// request is in flight, calls Shutdown, and reports what the handler saw.
func serve(label string, tie bool) {
	root, cancelRoot := context.WithCancel(context.Background()) // stands in for the signal context
	defer cancelRoot()
	started := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-time.After(200 * time.Millisecond):
			fmt.Fprint(w, "finished")
		case <-r.Context().Done():
			fmt.Fprint(w, "abandoned: ", r.Context().Err())
		}
	})}
	if tie {
		srv.BaseContext = func(net.Listener) context.Context { return root }
	}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	go srv.Serve(ln)

	reply := make(chan string, 1)
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String())
		if err != nil {
			reply <- err.Error()
			return
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		reply <- string(b)
	}()
	<-started
	cancelRoot() // SIGTERM
	srv.Shutdown(context.Background())
	fmt.Printf("%-34s the handler answered %q\n", label+":", <-reply)
}

func main() {
	serve("default BaseContext", false)
	serve("BaseContext = the signal context", true)
}
