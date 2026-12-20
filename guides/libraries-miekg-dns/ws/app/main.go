package main

import (
	"fmt"
	"log"
	"net"

	"github.com/miekg/dns"
)

func main() {
	// A tiny zone, written the way you'd write it in a zone file.
	var zone []dns.RR
	for _, line := range []string{
		"example.org. 300 IN A 192.0.2.10",
		"example.org. 300 IN MX 10 mail.example.org.",
		"example.org. 300 IN MX 20 backup.example.org.",
	} {
		rr, err := dns.NewRR(line)
		if err != nil {
			log.Fatal(err)
		}
		zone = append(zone, rr)
	}

	// A server looks a lot like net/http: a mux, a pattern, a handler.
	mux := dns.NewServeMux()
	mux.HandleFunc("example.org.", func(w dns.ResponseWriter, req *dns.Msg) {
		reply := new(dns.Msg)
		reply.SetReply(req)
		reply.Authoritative = true
		for _, rr := range zone {
			if rr.Header().Rrtype == req.Question[0].Qtype {
				reply.Answer = append(reply.Answer, rr)
			}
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

	// The client side: build a question, send it, read the answer.
	for _, qtype := range []uint16{dns.TypeA, dns.TypeMX} {
		q := new(dns.Msg)
		q.SetQuestion("example.org.", qtype)

		r, _, err := new(dns.Client).Exchange(q, pc.LocalAddr().String())
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("asked for %s: %d answer(s)\n", dns.TypeToString[qtype], len(r.Answer))
		for _, rr := range r.Answer {
			fmt.Println("  ", rr)
			if mx, ok := rr.(*dns.MX); ok {
				fmt.Println("   -> mail goes to", mx.Mx, "with preference", mx.Preference)
			}
		}
	}
}
