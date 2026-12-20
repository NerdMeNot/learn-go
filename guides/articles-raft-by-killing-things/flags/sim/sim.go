// Package sim is five computers, a network and a clock, all pretend.
//
// Nothing here is concurrent. Time moves one millisecond at a time, every message takes
// 5 to 15 of them to arrive, and all the randomness comes from one seed. So the same
// program with the same seed does exactly the same thing, every time you run it.
package sim

import (
	"fmt"
	"math/rand/v2"
)

// N is how many servers there are. They're numbered 1 to N.
const N = 5

// A Server is anything that can live in the simulation.
type Server interface {
	Tick()                     // one millisecond has passed
	Receive(from int, msg any) // a message has arrived
	Restart()                  // someone has switched you back on
}

type envelope struct {
	from, to int
	msg      any
}

// Net is the network, the clock and the power switches.
type Net struct {
	Now     int  // milliseconds since the start
	Quiet   bool // if true, Say prints nothing
	rng     *rand.Rand
	servers [N + 1]Server
	off     [N + 1]bool
	side    [N + 1]int
	last    [N + 1][N + 1]int
	mail    map[int][]envelope
	events  map[int][]func()
}

func New(seed uint64) *Net {
	return &Net{
		rng:    rand.New(rand.NewPCG(seed, seed)),
		mail:   map[int][]envelope{},
		events: map[int][]func(){},
	}
}

func (n *Net) Add(id int, s Server) { n.servers[id] = s }

// Send puts a message on the wire. Messages between the same two servers
// arrive in the order they were sent, like they would over one TCP connection.
func (n *Net) Send(from, to int, msg any) {
	at := max(n.Now+n.Between(5, 15), n.last[from][to]+1)
	n.last[from][to] = at
	n.mail[at] = append(n.mail[at], envelope{from, to, msg})
}

// Broadcast sends msg to everybody except the sender.
func (n *Net) Broadcast(from int, msg any) {
	for to := 1; to <= N; to++ {
		if to != from {
			n.Send(from, to, msg)
		}
	}
}

// Between rolls a number from lo to hi, inclusive.
func (n *Net) Between(lo, hi int) int { return lo + n.rng.IntN(hi-lo+1) }

// Up reports whether a server is switched on.
func (n *Net) Up(id int) bool { return !n.off[id] }

// Kill switches servers off. They stop running, and messages to them are lost.
func (n *Net) Kill(ids ...int) {
	for _, id := range ids {
		n.off[id] = true
	}
}

// Start switches servers back on, with whatever they had saved.
func (n *Net) Start(ids ...int) {
	for _, id := range ids {
		if n.off[id] {
			n.off[id] = false
			n.servers[id].Restart()
		}
	}
}

// Cut puts these servers on their own side of a broken network.
// They can still talk to each other, and so can all the others.
func (n *Net) Cut(ids ...int) {
	n.side = [N + 1]int{}
	for _, id := range ids {
		n.side[id] = 1
	}
}

// Heal fixes the network.
func (n *Net) Heal() { n.side = [N + 1]int{} }

// At schedules f to happen at the given millisecond.
func (n *Net) At(ms int, f func()) { n.events[ms] = append(n.events[ms], f) }

// Run lets time pass until the clock says until.
func (n *Net) Run(until int) {
	for n.Now < until {
		n.Now++
		for _, f := range n.events[n.Now] {
			f()
		}
		delete(n.events, n.Now)
		for _, e := range n.mail[n.Now] {
			if !n.off[e.to] && n.side[e.from] == n.side[e.to] {
				n.servers[e.to].Receive(e.from, e.msg)
			}
		}
		delete(n.mail, n.Now)
		for id := 1; id <= N; id++ {
			if !n.off[id] {
				n.servers[id].Tick()
			}
		}
	}
}

// Say prints a line with the time in front of it.
func (n *Net) Say(format string, args ...any) {
	if n.Quiet {
		return
	}
	fmt.Printf("%7dms  %s\n", n.Now, fmt.Sprintf(format, args...))
}
