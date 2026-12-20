// One more, against the finished code. The network breaks, we change the flag on the
// side that works, we get a real ok, and then somebody asks n1.
package main

import (
	"example.com/flags/raft"
	"example.com/flags/sim"
)

func main() {
	net := sim.New(8)
	servers := raft.New(net)

	net.At(1000, func() {
		net.Say("--- the network breaks: n1 and n2 on one side, n3, n4, n5 on the other ---")
		net.Cut(1, 2)
	})
	net.At(3000, func() {
		other := raft.Leader(net, servers)
		net.Say("you, to n%d: turn new_checkout off", other.ID())
		other.Set("off")
	})
	net.At(4500, func() {
		net.Say("a second and a half later, the checkout page asks n1: is new_checkout on?")
		servers[1].Ask()
	})
	net.Run(4500)
}
