// Package raft is where we end up: attempt 7, plus one rule about who you're allowed
// to vote for. It's leader election and the bare bones of log replication from the
// Raft paper (https://raft.github.io/raft.pdf), and it leaves out a great deal.
package raft

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"example.com/flags/sim"
)

const (
	follower = iota
	candidate
	leader
)

// An Entry is one line in the diary.
type Entry struct {
	Term  int    // who was in charge when it was written
	Value string // "on" or "off"
}

type Server struct {
	// saved to disk, so it survives being switched off
	term     int
	votedFor int
	diary    []Entry

	// only in memory
	id       int
	role     int
	votes    int
	quietFor int
	timeout  int
	agreed   int            // how many lines of the diary are safely on 3 servers
	has      [sim.N + 1]int // leader only: how many lines each server says it has
	waiting  []request      // leader only: changes we haven't answered yet
	net      *sim.Net

	// OnOK, if set, is called with each value this server says ok to.
	OnOK func(value string)
}

// A Rule decides whether a candidate's diary is good enough to get my vote.
type Rule func(myLastTerm, myLines, theirLastTerm, theirLines int) bool

// NewestWins is Raft's rule (section 5.4.1 of the paper).
func NewestWins(myLastTerm, myLines, theirLastTerm, theirLines int) bool {
	if theirLastTerm != myLastTerm {
		return theirLastTerm > myLastTerm // whoever heard from a newer leader
	}
	return theirLines >= myLines // same leader: whoever heard more from it
}

// LongestWins is the rule you'd probably guess. It's here so we can test it.
func LongestWins(myLastTerm, myLines, theirLastTerm, theirLines int) bool {
	return theirLines >= myLines
}

// AnyoneWillDo is what we had before: no rule at all.
func AnyoneWillDo(myLastTerm, myLines, theirLastTerm, theirLines int) bool {
	return true
}

// Trust is the rule the servers vote by.
var Trust Rule = NewestWins

// request is somebody waiting to hear whether their change was saved.
type request struct {
	line, term, since int
}

// voteForMe now has to describe the candidate's diary.
type voteForMe struct {
	term     int
	lastTerm int // the term on the last line of my diary
	lines    int // how many lines it has
}
type youHaveMyVote struct{ term int }

// stillHere now carries the leader's diary, and how much of it is safe.
type stillHere struct {
	term   int
	diary  []Entry
	agreed int
}

// gotIt is a follower's answer: my diary has this many lines now.
type gotIt struct{ term, lines int }

// New makes the five servers and plugs them into the network.
func New(net *sim.Net) (servers [sim.N + 1]*Server) {
	for id := 1; id <= sim.N; id++ {
		s := &Server{id: id, net: net, diary: []Entry{{0, "on"}}, agreed: 1}
		s.wait()
		net.Add(id, s)
		servers[id] = s
	}
	return servers
}

// Set is somebody asking this server to change the flag. It doesn't answer yet.
func (s *Server) Set(value string) {
	if s.role != leader {
		s.net.Say("  n%d: I'm not the leader", s.id)
		return
	}
	s.diary = append(s.diary, Entry{s.term, value})
	s.has[s.id] = len(s.diary)
	s.waiting = append(s.waiting, request{len(s.diary), s.term, s.net.Now})
}

// Flag is the value of the last change that three servers agreed on.
func (s *Server) Flag() string { return s.diary[s.agreed-1].Value }

func (s *Server) wait() {
	s.quietFor = 0
	s.timeout = s.net.Between(150, 300)
}

func (s *Server) Tick() {
	s.quietFor++
	if s.role == leader {
		if s.net.Now%50 == 0 {
			s.net.Broadcast(s.id, stillHere{s.term, slices.Clone(s.diary), s.agreed})
		}
		s.answer()
		return
	}
	if s.quietFor >= s.timeout {
		s.term++
		s.role = candidate
		s.votedFor, s.votes = s.id, 1
		s.wait()
		s.net.Say("n%d: election %d. vote for me!", s.id, s.term)
		s.net.Broadcast(s.id, voteForMe{s.term, s.lastTerm(), len(s.diary)})
	}
}

// answer replies to anybody whose change is now safe, or has waited too long.
func (s *Server) answer() {
	s.waiting = slices.DeleteFunc(s.waiting, func(r request) bool {
		switch {
		case r.term == s.term && s.agreed >= r.line:
			s.net.Say("  n%d: ok. %d of us have written it down", s.id, s.howMany(r.line))
			if s.OnOK != nil {
				s.OnOK(s.diary[r.line-1].Value)
			}
		case s.net.Now-r.since >= 1000:
			s.net.Say("  n%d: sorry, I can't promise that. it's been a second and only %d of us have written it down", s.id, s.howMany(r.line))
		default:
			return false
		}
		return true
	})
}

func (s *Server) howMany(line int) (n int) {
	for _, lines := range s.has {
		if lines >= line {
			n++
		}
	}
	return n
}

func (s *Server) lastTerm() int { return s.diary[len(s.diary)-1].Term }

func (s *Server) see(term int) {
	if term > s.term {
		s.term, s.role, s.votedFor = term, follower, 0
		s.waiting = nil
	}
}

func (s *Server) Receive(from int, msg any) {
	switch m := msg.(type) {
	case voteForMe:
		s.see(m.term)
		if m.term == s.term && (s.votedFor == 0 || s.votedFor == from) {
			if !Trust(s.lastTerm(), len(s.diary), m.lastTerm, m.lines) {
				s.net.Say("  n%d: no, n%d. you're missing things I know", s.id, from)
				return
			}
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
				s.has = [sim.N + 1]int{}
				s.has[s.id] = len(s.diary)
				s.net.Say("n%d: that's 3 votes. I'm the leader", s.id)
			}
		}

	case stillHere:
		s.see(m.term)
		if m.term == s.term {
			s.role = follower
			s.wait()
			s.diary = m.diary // whatever the leader's diary says, mine says
			s.agreed = min(m.agreed, len(s.diary))
			s.net.Send(s.id, from, gotIt{s.term, len(s.diary)})
		}

	case gotIt:
		if s.role == leader && m.term == s.term {
			s.has[from] = m.lines
			// the newest line of ours that three servers have is safe,
			// and so is everything above it
			for line := len(s.diary); line > s.agreed && s.diary[line-1].Term == s.term; line-- {
				if s.howMany(line) >= 3 {
					s.agreed = line
					break
				}
			}
		}
	}
}

func (s *Server) Restart() {
	s.role = follower
	s.waiting = nil
	s.wait()
}

// Leader returns the running server that thinks it leads the newest term, or nil.
func Leader(net *sim.Net, servers [sim.N + 1]*Server) *Server {
	var best *Server
	for id := 1; id <= sim.N; id++ {
		s := servers[id]
		if net.Up(id) && s.role == leader && (best == nil || s.term > best.term) {
			best = s
		}
	}
	return best
}

// Show prints every diary. The number in front of each line is its term.
func Show(net *sim.Net, servers [sim.N + 1]*Server) {
	for id := 1; id <= sim.N; id++ {
		s := servers[id]
		if !net.Up(id) {
			fmt.Printf("           n%d  is switched off\n", id)
			continue
		}
		var lines []string
		for _, e := range s.diary {
			lines = append(lines, strconv.Itoa(e.Term)+":"+e.Value)
		}
		out := "           n" + strconv.Itoa(id) + "  " + pad(strings.Join(lines, "  "), 14) + "new_checkout is " + s.Flag()
		if s.role == leader {
			out += "   (thinks it's the leader, term " + strconv.Itoa(s.term) + ")"
		}
		fmt.Println(out)
	}
}

func pad(s string, n int) string { return s + strings.Repeat(" ", max(2, n-len(s))) }

// Ask is somebody asking this server what the flag is.
func (s *Server) Ask() {
	if s.role != leader {
		s.net.Say("  n%d: I'm not the leader", s.id)
		return
	}
	s.net.Say("  n%d: new_checkout is %s", s.id, s.Flag())
}

// ID is the server's number.
func (s *Server) ID() int { return s.id }

// IsLeader reports whether this server thinks it's the leader.
func (s *Server) IsLeader() bool { return s.role == leader }

// Agreed returns the part of the diary this server knows is safe.
func (s *Server) Agreed() []Entry { return s.diary[:s.agreed] }
