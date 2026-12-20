package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

var result = make(chan string)

// slow stands in for a report that takes a second to build.
func slow(ctx context.Context) {
	select {
	case <-ctx.Done():
		result <- "told the client left, stopped early"
	case <-time.After(time.Second):
		result <- "never told, did all the work"
	}
}

func hertz(addr string, sense bool) {
	h := server.New(server.WithHostPorts(addr),
		server.WithSenseClientDisconnection(sense))
	h.GET("/report", func(ctx context.Context, c *app.RequestContext) {
		slow(ctx)
	})
	go h.Run()
}

func main() {
	hlog.SetLevel(hlog.LevelWarn)

	hertz("127.0.0.1:8081", false)
	hertz("127.0.0.1:8082", true)
	go http.ListenAndServe("127.0.0.1:8083", http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) { slow(r.Context()) }))

	giveUp("hertz, as it comes:        ", "127.0.0.1:8081")
	giveUp("hertz, sensing disconnects:", "127.0.0.1:8082")
	giveUp("net/http:                  ", "127.0.0.1:8083")
}

// giveUp asks for the report and hangs up after 100 milliseconds.
func giveUp(name, addr string) {
	for {
		if c, err := net.Dial("tcp", addr); err == nil {
			c.Close()
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	client := &http.Client{Timeout: 100 * time.Millisecond}
	client.Get("http://" + addr + "/report") // times out, on purpose
	fmt.Println(name, <-result)
}
