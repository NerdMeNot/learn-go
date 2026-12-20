package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

const addr = "127.0.0.1:8080"

func main() {
	hlog.SetLevel(hlog.LevelWarn)
	h := server.New(server.WithHostPorts(addr))

	bobArrived := make(chan struct{})
	logged := make(chan struct{})

	h.GET("/delete-account", func(ctx context.Context, c *app.RequestContext) {
		saved := c.Copy()
		// An audit log that runs "later", so the reply isn't held up.
		go func() {
			<-bobArrived
			fmt.Println("audit log, using c:       deleted", c.Query("user"))
			fmt.Println("audit log, using c.Copy(): deleted", saved.Query("user"))
			close(logged)
		}()
		c.String(200, "ok")
	})

	h.GET("/home", func(ctx context.Context, c *app.RequestContext) {
		close(bobArrived)
		<-logged
		c.String(200, "ok")
	})

	go h.Run()
	waitFor(addr)

	// Two requests, one after the other, on the same connection.
	get("/delete-account?user=alice")
	get("/home?user=bob")
}

func get(path string) {
	resp, err := http.Get("http://" + addr + path)
	if err != nil {
		panic(err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
}

func waitFor(addr string) {
	for {
		if c, err := net.Dial("tcp", addr); err == nil {
			c.Close()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}
