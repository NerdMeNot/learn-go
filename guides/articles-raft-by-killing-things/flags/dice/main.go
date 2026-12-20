// Attempt 5: the same election, except everybody has a different amount of patience.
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
	term     int // which election we're up to
	votedFor int // who got my vote this term. 0 means nobody yet
	votes    int // how many votes I've collected
	quietFor int // milliseconds since I last had a reason to wait
	timeout  int // how much silence I'll put up with this time
	net      *sim.Net
}

// the three things servers say to each other
type voteForMe struct{ term int }
type youHaveMyVote struct{ term int }
type stillHere struct{ term int }

// wait starts the clock again, with a new roll of the dice for how long.
func (s *server) wait() {
	s.quietFor = 0
	s.timeout = s.net.Between(150, 300)
}

func (s *server) Tick() {
	s.quietFor++
	if s.role == leader {
		if s.net.Now%50 == 0 {
			s.net.Broadcast(s.id, stillHere{s.term})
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
			s.net.Say("  n%d: ok n%d, you have my vote", s.id, from)
			s.net.Send(s.id, from, youHaveMyVote{s.term})
		}
	case youHaveMyVote:
		if s.role == candidate && m.term == s.term {
			s.votes++
			if s.votes == 3 {
				s.role = leader
				elected++
				s.net.Say("n%d: that's 3 votes. I'm the leader", s.id)
			}
		}
	case stillHere:
		s.see(m.term)
		if m.term == s.term {
			s.role = follower
			s.wait()
		}
	}
}

func (s *server) Restart() {
	s.role = follower // term and votedFor were saved to disk
	s.wait()
}

var elected int

func main() {
	net := sim.New(1)
	var servers [sim.N + 1]*server
	for id := 1; id <= sim.N; id++ {
		servers[id] = &server{id: id, net: net}
		servers[id].wait()
		net.Add(id, servers[id])
	}
	killLeader := func() {
		for id, s := range servers {
			if id > 0 && net.Up(id) && s.role == leader {
				net.Say("--- we switch off n%d, the leader ---", id)
				net.Kill(id)
			}
		}
	}

	net.At(2000, killLeader)
	net.At(4000, killLeader)
	net.At(6000, killLeader)
	net.Run(6700)

	fmt.Println("\n  ... let's leave these two running for an hour ...")
	fmt.Println()
	net.Quiet = true
	before := elected
	net.Run(3606000)
	net.Quiet = false
	net.Say("leaders elected in the last hour: %d", elected-before)
}
