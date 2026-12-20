// Attempt 3: the leader says "still here" every 50ms. If you haven't heard that
// for 200ms, assume it's dead and take over.
package main

import (
	"fmt"

	"example.com/flags/sim"
)

type server struct {
	id        int
	leader    bool
	lastHeard int
	net       *sim.Net
}

type stillHere struct{}

func (s *server) Tick() {
	now := s.net.Now
	switch {
	case s.leader && now%50 == 0:
		s.net.Broadcast(s.id, stillHere{})
	case !s.leader && now-s.lastHeard > 200:
		s.net.Say("n%d: it's been too quiet. I'M THE LEADER NOW", s.id)
		s.leader = true
		s.net.Broadcast(s.id, stillHere{})
	}
}

func (s *server) Receive(from int, msg any) {
	s.lastHeard = s.net.Now
}

func (s *server) Restart() {}

func main() {
	net := sim.New(1)
	var servers [sim.N + 1]*server
	for id := 1; id <= sim.N; id++ {
		servers[id] = &server{id: id, net: net, leader: id == 1}
		net.Add(id, servers[id])
	}
	who := func() {
		net.Say("who thinks they're the leader?")
		for id := 1; id <= sim.N; id++ {
			switch {
			case !net.Up(id):
				fmt.Printf("           n%d is switched off\n", id)
			case servers[id].leader:
				fmt.Printf("           n%d: me\n", id)
			default:
				fmt.Printf("           n%d: not me\n", id)
			}
		}
	}

	net.At(500, who)
	net.At(1025, func() { net.Say("--- we switch off n1 ---"); net.Kill(1) })
	net.At(3000, who)
	net.Run(3000)
}
