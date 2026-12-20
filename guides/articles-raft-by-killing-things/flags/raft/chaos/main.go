// Three thousand bad days, for each of three voting rules. On each day we switch
// servers off and on, break and fix the network, and change the flag, all at random.
// At the end we fix everything and check one thing: is every change we said "ok" to
// still in the diary?
package main

import (
	"fmt"
	"math/rand/v2"

	"example.com/flags/raft"
	"example.com/flags/sim"
)

const days = 3000

func badDay(seed uint64) (oks int, lost bool) {
	net := sim.New(seed)
	net.Quiet = true
	servers := raft.New(net)

	var promised []string // every value a client was told "ok" for
	for _, s := range servers[1:] {
		s.OnOK = func(value string) { promised = append(promised, value) }
	}
	changes := 0
	change := func(s *raft.Server) {
		changes++
		s.Set(fmt.Sprintf("change-%d", changes))
	}

	dice := rand.New(rand.NewPCG(seed, 99))
	for range 40 {
		net.Run(net.Now + 100 + dice.IntN(500))
		id := 1 + dice.IntN(sim.N)
		switch dice.IntN(8) {
		case 0:
			net.Kill(id)
		case 1, 2:
			net.Start(id)
		case 3:
			net.Cut(id, 1+dice.IntN(sim.N))
		case 4:
			net.Heal()
		default:
			// a client finds somebody who says they're the leader. it might be an old one
			for i := range sim.N {
				s := servers[1+(id+i)%sim.N]
				if net.Up(s.ID()) && s.IsLeader() {
					change(s)
					break
				}
			}
		}
	}

	// the bad day is over. everything on, everything connected, one last change.
	net.Heal()
	net.Start(1, 2, 3, 4, 5)
	net.Run(net.Now + 5000)
	change(raft.Leader(net, servers))
	net.Run(net.Now + 2000)

	kept := map[string]bool{}
	for _, e := range raft.Leader(net, servers).Agreed() {
		kept[e.Value] = true
	}
	for _, value := range promised {
		if !kept[value] {
			lost = true
		}
	}
	return len(promised), lost
}

func main() {
	rules := []struct {
		name string
		rule raft.Rule
	}{
		{"vote for anyone who asks", raft.AnyoneWillDo},
		{"vote for the longest diary", raft.LongestWins},
		{"vote for the newest diary", raft.NewestWins},
	}
	for _, r := range rules {
		raft.Trust = r.rule
		bad, total := 0, 0
		for seed := uint64(1); seed <= days; seed++ {
			oks, lost := badDay(seed)
			total += oks
			if lost {
				bad++
			}
		}
		fmt.Printf("%-28s %5d oks given. broke a promise on %3d days out of %d\n", r.name, total, bad, days)
	}
}
