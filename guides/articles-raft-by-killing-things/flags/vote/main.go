// Attempt 4: you can't just take over. You need three votes out of five.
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
	net      *sim.Net
}

// the three things servers say to each other
type voteForMe struct{ term int }
type youHaveMyVote struct{ term int }
type stillHere struct{ term int }

// how long to put up with silence before calling an election
func (s *server) patience() int { return 200 }

func (s *server) Tick() {
	s.quietFor++
	if s.role == leader {
		if s.net.Now%50 == 0 {
			s.net.Broadcast(s.id, stillHere{s.term})
		}
		return
	}
	if s.quietFor >= s.patience() {
		s.term++
		s.role = candidate
		s.votedFor, s.votes = s.id, 1 // I vote for me
		s.quietFor = 0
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
			s.votedFor, s.quietFor = from, 0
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
			s.role, s.quietFor = follower, 0
		}
	}
}

func (s *server) Restart() {}

var elected int

func main() {
	net := sim.New(1)
	var servers [sim.N + 1]*server
	for id := 1; id <= sim.N; id++ {
		servers[id] = &server{id: id, net: net}
		net.Add(id, servers[id])
	}
	count := func() {
		net.Say("how did election %d go? (you need 3)", servers[1].term)
		for id := 1; id <= sim.N; id++ {
			fmt.Printf("           n%d has %d vote, from n%d\n", id, servers[id].votes, servers[id].votedFor)
		}
	}

	net.At(350, count)
	net.Run(590)

	fmt.Println("\n  ... let's leave it running for an hour ...")
	fmt.Println()
	net.Quiet = true
	net.Run(3600100)
	net.Quiet = false
	net.Say("elections held: %d. leaders elected: %d", servers[1].term, elected)
}
