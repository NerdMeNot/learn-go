package main

import (
	"fmt"
	"log"
	"net"

	"github.com/miekg/dns"
)

func main() {
	// A server that knows one name. Everything else under example.org. is NXDOMAIN.
	mux := dns.NewServeMux()
	mux.HandleFunc("example.org.", func(w dns.ResponseWriter, req *dns.Msg) {
		reply := new(dns.Msg)
		if req.Question[0].Name == "example.org." {
			reply.SetReply(req)
			rr, _ := dns.NewRR("example.org. 300 IN A 192.0.2.10")
			reply.Answer = append(reply.Answer, rr)
		} else {
			reply.SetRcode(req, dns.RcodeNameError)
		}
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

	for _, name := range []string{"example.org.", "nope.example.org.", "example.com."} {
		q := new(dns.Msg)
		q.SetQuestion(name, dns.TypeA)
		r, _, err := new(dns.Client).Exchange(q, pc.LocalAddr().String())

		// The check most people write first:
		if err != nil {
			fmt.Printf("%-18s failed: %v\n", name, err)
			continue
		}
		fmt.Printf("%-18s err=nil  rcode=%-8s answers=%d\n", name, dns.RcodeToString[r.Rcode], len(r.Answer))

		// The check you want next:
		if r.Rcode != dns.RcodeSuccess {
			fmt.Printf("%-18s so the lookup did not work\n", "")
		}
	}
}
