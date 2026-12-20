// Attempt 6: elections that work, and the thing we actually came for: a feature flag.
// The leader takes a change, says ok, and passes it on with its next "still here".
package main

import (
	"fmt"

	"example.com/flags/sim"
)

const (
	follower = iota
	candidate
	leader
)

type server struct {
	id       int
	role     int
	term     int    // which election we're up to
	votedFor int    // who got my vote this term. 0 means nobody yet
	votes    int    // how many votes I've collected
	quietFor int    // milliseconds since I last had a reason to wait
	timeout  int    // how much silence I'll put up with this time
	checkout string // the feature flag: "on" or "off"
	net      *sim.Net
}

// the three things servers say to each other
type voteForMe struct{ term int }
type youHaveMyVote struct{ term int }
type stillHere struct {
	term     int
	checkout string
}

// Set is somebody asking this server to change the flag.
func (s *server) Set(value string) {
	if s.role != leader {
		s.net.Say("  n%d: I'm not the leader", s.id)
		return
	}
	s.checkout = value
	s.net.Say("  n%d: ok, new_checkout is %s", s.id, value)
}

// wait starts the clock again, with a new roll of the dice for how long.
func (s *server) wait() {
	s.quietFor = 0
	s.timeout = s.net.Between(150, 300)
}

func (s *server) Tick() {
	s.quietFor++
	if s.role == leader {
		if s.net.Now%50 == 0 {
			s.net.Broadcast(s.id, stillHere{s.term, s.checkout})
		}
		return
	}
	if s.quietFor >= s.timeout {
		s.term++
		s.role = candidate
		s.votedFor, s.votes = s.id, 1 // I vote for me
		s.wait()
		s.net.Say("n%d: election %d. vote for me!", s.id, s.term)
		s.net.Broadcast(s.id, voteForMe{s.term})
	}
}

func (s *server) see(term int) {
	if term > s.term { // there's been an election I didn't know about
		s.term, s.role, s.votedFor = term, follower, 0
	}
}

func (s *server) Receive(from int, msg any) {
	switch m := msg.(type) {
	case voteForMe:
		s.see(m.term)
		if m.term == s.term && (s.votedFor == 0 || s.votedFor == from) {
			s.votedFor = from
			s.wait()
			s.net.Send(s.id, from, youHaveMyVote{s.term})
		}
	case youHaveMyVote:
		if s.role == candidate && m.term == s.term {
			s.votes++
			if s.votes == 3 {
				s.role = leader
				s.net.Say("n%d: that's 3 votes. I'm the leader", s.id)
			}
		}
	case stillHere:
		s.see(m.term)
		if m.term == s.term {
			s.role, s.checkout = follower, m.checkout
			s.wait()
		}
	}
}

func (s *server) Restart() {
	s.role = follower // term and votedFor were saved to disk
	s.wait()
}

func main() {
	net := sim.New(8)
	var servers [sim.N + 1]*server
	for id := 1; id <= sim.N; id++ {
		servers[id] = &server{id: id, checkout: "on", net: net}
		servers[id].wait()
		net.Add(id, servers[id])
	}
	show := func() {
		net.Say("is new_checkout on?")
		for id := 1; id <= sim.N; id++ {
			s := servers[id]
			if s.role == leader {
				fmt.Printf("           n%d says %-3s  (and thinks it's the leader, term %d)\n", id, s.checkout, s.term)
			} else {
				fmt.Printf("           n%d says %s\n", id, s.checkout)
			}
		}
	}

	net.At(1000, func() {
		net.Say("--- the network breaks: n1 and n2 on one side, n3, n4, n5 on the other ---")
		net.Cut(1, 2)
	})
	net.At(3000, func() {
		net.Say("you, to n1: turn new_checkout off")
		servers[1].Set("off")
	})
	net.At(3500, show)
	net.At(5000, func() {
		net.Say("--- the network is fixed ---")
		net.Heal()
	})
	net.At(6500, show)
	net.Run(6500)
}
