// Attempt 2: n1 is the leader. Only n1 takes changes, and it tells the others.
package main

import (
	"fmt"

	"example.com/flags/sim"
)

const leader = 1

type server struct {
	id       int
	checkout string
	net      *sim.Net
}

type update struct{ value string }

// Set reports whether this server was willing to take the change.
func (s *server) Set(value string) bool {
	if s.id != leader {
		return false // not my job
	}
	s.checkout = value
	s.net.Broadcast(s.id, update{value})
	return true
}

func (s *server) Receive(from int, msg any) { s.checkout = msg.(update).value }

func (s *server) Tick()    {}
func (s *server) Restart() {}

func main() {
	net := sim.New(1)
	var servers [sim.N + 1]*server
	for id := 1; id <= sim.N; id++ {
		servers[id] = &server{id: id, checkout: "on", net: net}
		net.Add(id, servers[id])
	}

	// try asks each server in turn until one of them takes the change.
	try := func(value string) {
		for id := 1; id <= sim.N; id++ {
			switch {
			case !net.Up(id):
				net.Say("  n%d: (no answer)", id)
			case servers[id].Set(value):
				net.Say("  n%d: ok", id)
				return
			default:
				net.Say("  n%d: not my job, ask n1", id)
			}
		}
	}
	show := func() {
		net.Say("is new_checkout on?")
		for id := 1; id <= sim.N; id++ {
			if net.Up(id) {
				fmt.Printf("           n%d says %s\n", id, servers[id].checkout)
			} else {
				fmt.Printf("           n%d is switched off\n", id)
			}
		}
	}

	net.At(100, func() { net.Say("you: turn new_checkout off"); try("off") })
	net.At(102, func() { net.Say("the deploy script: turn new_checkout on"); try("on") })
	net.At(500, show)

	net.At(1000, func() { net.Say("--- we switch off n1 ---"); net.Kill(1) })
	net.At(2000, func() { net.Say("you: turn new_checkout off"); try("off") })
	net.At(3602000, func() { net.Say("an hour later. you: turn new_checkout off, PLEASE"); try("off") })
	net.At(3602400, show)
	net.Run(3602500)
}
