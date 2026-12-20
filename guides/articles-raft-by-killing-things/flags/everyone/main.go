// Attempt 1: nobody is in charge. Whoever hears about a change tells everybody else.
package main

import (
	"fmt"

	"example.com/flags/sim"
)

type server struct {
	id       int
	checkout string // the feature flag: "on" or "off"
	net      *sim.Net
}

// a message between servers: "the flag is this now"
type update struct{ value string }

// Set is what happens when somebody changes the flag on this server.
func (s *server) Set(who, value string) {
	s.net.Say("%s, to n%d: turn new_checkout %s", who, s.id, value)
	s.checkout = value
	s.net.Broadcast(s.id, update{value})
}

// Receive is what happens when another server tells this one about a change.
func (s *server) Receive(from int, msg any) {
	s.checkout = msg.(update).value
	s.net.Say("    n%d hears from n%d: %s", s.id, from, s.checkout)
}

func (s *server) Tick()    {}
func (s *server) Restart() {}

func main() {
	net := sim.New(1)
	var servers [sim.N + 1]*server
	for id := 1; id <= sim.N; id++ {
		servers[id] = &server{id: id, checkout: "on", net: net}
		net.Add(id, servers[id])
	}

	net.At(100, func() { servers[1].Set("you", "off") })
	net.At(102, func() { servers[5].Set("the deploy script", "on") })
	net.Run(500)

	fmt.Println()
	fmt.Println("every message has arrived. is new_checkout on?")
	for id := 1; id <= sim.N; id++ {
		fmt.Printf("  n%d says %s\n", id, servers[id].checkout)
	}
}
