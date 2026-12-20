package main

import (
	"fmt"
	"log"
	"net"
	"strings"

	"github.com/miekg/dns"
)

// A name with a lot of TXT records, about 2.5 KB when packed.
func bigReply(req *dns.Msg) *dns.Msg {
	reply := new(dns.Msg)
	reply.SetReply(req)
	for i := 0; i < 40; i++ {
		rr := &dns.TXT{
			Hdr: dns.RR_Header{Name: req.Question[0].Name, Rrtype: dns.TypeTXT, Class: dns.ClassINET, Ttl: 60},
			Txt: []string{fmt.Sprintf("record %02d %s", i, strings.Repeat("x", 40))},
		}
		reply.Answer = append(reply.Answer, rr)
	}
	return reply
}

func start(handler dns.HandlerFunc, network string) (addr string, stop func()) {
	started := make(chan struct{})
	srv := &dns.Server{Handler: handler, NotifyStartedFunc: func() { close(started) }}
	var l net.Listener
	var pc net.PacketConn
	var err error
	if network == "tcp" {
		l, err = net.Listen("tcp", "127.0.0.1:0")
		srv.Listener = l
		addr = l.Addr().String()
	} else {
		pc, err = net.ListenPacket("udp", "127.0.0.1:0")
		srv.PacketConn = pc
		addr = pc.LocalAddr().String()
	}
	if err != nil {
		log.Fatal(err)
	}
	go srv.ActivateAndServe()
	<-started
	return addr, func() { srv.Shutdown() }
}

func main() {
	// First server: writes the whole answer, however big it is.
	naive := func(w dns.ResponseWriter, req *dns.Msg) { w.WriteMsg(bigReply(req)) }
	// Second server: trims the answer to what the client said it can take.
	careful := func(w dns.ResponseWriter, req *dns.Msg) {
		reply := bigReply(req)
		size := dns.MinMsgSize
		if opt := req.IsEdns0(); opt != nil {
			size = int(opt.UDPSize())
		}
		if _, isTCP := w.RemoteAddr().(*net.TCPAddr); isTCP {
			size = dns.MaxMsgSize
		}
		reply.Truncate(size)
		w.WriteMsg(reply)
	}

	naiveUDP, stop1 := start(naive, "udp")
	defer stop1()
	carefulUDP, stop2 := start(careful, "udp")
	defer stop2()
	carefulTCP, stop3 := start(careful, "tcp")
	defer stop3()

	q := new(dns.Msg)
	q.SetQuestion("big.example.org.", dns.TypeTXT)

	r, _, err := new(dns.Client).Exchange(q, naiveUDP)
	fmt.Printf("untrimmed over UDP: err=%v, answers=%d\n", err, len(r.Answer))

	// The same question, but telling the server we can take 4096 bytes (EDNS0).
	big := q.Copy()
	big.SetEdns0(4096, false)
	r, _, err = new(dns.Client).Exchange(big, naiveUDP)
	fmt.Printf("asking for 4096:    err=%v, answers=%d\n", err, len(r.Answer))

	r, _, err = new(dns.Client).Exchange(q, carefulUDP)
	fmt.Printf("trimmed over UDP:   err=%v, answers=%d, truncated=%v\n", err, len(r.Answer), r.Truncated)

	if r.Truncated {
		tcp := &dns.Client{Net: "tcp"}
		r, _, err = tcp.Exchange(q, carefulTCP)
		fmt.Printf("retried over TCP:   err=%v, answers=%d, truncated=%v\n", err, len(r.Answer), r.Truncated)
	}
}
