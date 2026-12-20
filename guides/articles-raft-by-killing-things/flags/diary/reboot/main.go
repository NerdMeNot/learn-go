// No broken network this time. Two servers are down for a change, and then the leader dies.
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
			fmt.Println()
		}
	}

	net.At(1000, func() {
		net.Say("--- n4 and n5 go down for a kernel update ---")
		net.Kill(4, 5)
	})
	net.At(2000, func() {
		net.Say("you, to n1: turn new_checkout off")
		servers[1].Set("off")
	})
	net.At(3000, show("the diaries:"))
	net.At(3500, func() {
		net.Say("--- n1 dies. n4 and n5 finish rebooting ---")
		net.Kill(1)
		net.Start(4, 5)
	})
	net.At(5500, show("the diaries now:"))
	net.Run(5500)
}
