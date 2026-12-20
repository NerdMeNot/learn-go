package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"github.com/miekg/dns"
)

func main() {
	rr, _ := dns.NewRR("example.org. 300 IN A 192.0.2.10")

	mux := dns.NewServeMux()
	// This handler builds a fresh message and fills in the answer.
	mux.HandleFunc("forgot.example.org.", func(w dns.ResponseWriter, req *dns.Msg) {
		reply := new(dns.Msg)
		reply.Answer = append(reply.Answer, rr)
		w.WriteMsg(reply)
	})
	// This one starts from SetReply, which copies the ID and the question.
	mux.HandleFunc("example.org.", func(w dns.ResponseWriter, req *dns.Msg) {
		reply := new(dns.Msg)
		reply.SetReply(req)
		reply.Answer = append(reply.Answer, rr)
		w.WriteMsg(reply)
	})

	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	started := make(chan struct{})
	srv := &dns.Server{PacketConn: pc, Handler: mux, NotifyStartedFunc: func() { close(started) }}
	go srv.ActivateAndServe()
	<-started
	defer srv.Shutdown()

	c := &dns.Client{Timeout: 500 * time.Millisecond}
	for _, name := range []string{"forgot.example.org.", "example.org."} {
		q := new(dns.Msg)
		q.SetQuestion(name, dns.TypeA)

		start := time.Now()
		r, _, err := c.Exchange(q, pc.LocalAddr().String())
		took := time.Since(start).Round(100 * time.Millisecond)
		if err != nil {
			fmt.Printf("%-20s error after %v, a timeout: %v\n", name, took, errors.Is(err, os.ErrDeadlineExceeded))
			continue
		}
		fmt.Printf("%-20s answered after %v: %v\n", name, took, r.Answer[0])
	}
}
