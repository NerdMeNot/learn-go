// The same broken network as attempt 6, against the servers with diaries.
package main

import (
	"fmt"

	"example.com/flags/diary"
	"example.com/flags/sim"
)

func main() {
	net := sim.New(8)
	servers := diary.New(net)
	show := func(what string) func() {
		return func() {
			net.Say("%s", what)
			diary.Show(net, servers)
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
	net.At(4500, func() {
		other := diary.Leader(net, servers) // the leader with the newest term
		net.Say("you, to n%d, over on the other side: turn new_checkout off", other.ID())
		other.Set("off")
	})
	net.At(5500, show("the diaries, with the network still broken:"))
	net.At(6000, func() {
		fmt.Println()
		net.Say("--- the network is fixed ---")
		net.Heal()
	})
	net.At(7500, show("the diaries now:"))
	net.Run(7500)
}
