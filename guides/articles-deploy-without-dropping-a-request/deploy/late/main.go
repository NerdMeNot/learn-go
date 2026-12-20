// late asks: the server has already accepted my connection, but I haven't sent my
// request yet. If it starts shutting down now, do I get an answer?
//
//	go run ./late              call Shutdown, then send the request
//	go run ./late -close-first close the listener, send the request, call Shutdown after
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

func main() {
	closeFirst := flag.Bool("close-first", false, "close the listener and wait before calling Shutdown")
	flag.Parse()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	accepted := make(chan struct{})
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Println("handler: running")
		}),
		ConnState: func(c net.Conn, state http.ConnState) {
			if state == http.StateNew {
				close(accepted)
			}
		},
	}
	go srv.Serve(ln)

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		log.Fatal(err)
	}
	<-accepted
	fmt.Println("server:  accepted the connection")

	done := make(chan struct{})
	shutdown := func() {
		srv.Shutdown(context.Background())
		close(done)
	}
	if *closeFirst {
		ln.Close()
		fmt.Println("server:  closed the listener. not calling Shutdown yet")
	} else {
		go shutdown()
		fmt.Println("server:  called Shutdown")
	}

	time.Sleep(500 * time.Millisecond)
	fmt.Println("client:  sending my request")
	fmt.Fprint(conn, "GET / HTTP/1.1\r\nHost: example.com\r\nConnection: close\r\n\r\n")

	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		fmt.Println("client:  no answer:", err)
	} else {
		fmt.Println("client:  got", strings.TrimSpace(reply))
	}

	if *closeFirst {
		go shutdown()
		fmt.Println("server:  called Shutdown")
	}
	<-done
}
