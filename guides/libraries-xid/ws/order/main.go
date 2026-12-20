// Two processes make IDs during the same second. Do the IDs sort in the order they were made?
package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/rs/xid"
)

type made struct {
	at   int64 // when it was made, in nanoseconds
	who  string
	id   string
	wait bool
}

func main() {
	if len(os.Args) > 2 && os.Args[1] == "child" {
		// A child: make five IDs, 20ms apart, and report each with the time it was made.
		for range 5 {
			fmt.Println(time.Now().UnixNano(), os.Args[2], xid.New())
			time.Sleep(20 * time.Millisecond)
		}
		return
	}

	// Start the children early in a fresh second, so all ten IDs share one second.
	time.Sleep(time.Until(time.Now().Truncate(time.Second).Add(1100 * time.Millisecond)))

	var (
		mu  sync.Mutex
		all []made
		wg  sync.WaitGroup
	)
	for _, name := range []string{"A", "B"} {
		cmd := exec.Command(os.Args[0], "child", name)
		out, err := cmd.StdoutPipe()
		if err != nil {
			panic(err)
		}
		if err := cmd.Start(); err != nil {
			panic(err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			sc := bufio.NewScanner(out)
			for sc.Scan() {
				var m made
				fmt.Sscan(sc.Text(), &m.at, &m.who, &m.id)
				mu.Lock()
				all = append(all, m)
				mu.Unlock()
			}
			cmd.Wait()
		}()
	}
	wg.Wait()

	sort.Slice(all, func(i, j int) bool { return all[i].at < all[j].at })
	var ids []string
	var who []string
	fmt.Println("in the order they were made:")
	for _, m := range all {
		fmt.Println("  ", m.who, m.id)
		ids = append(ids, m.id)
		who = append(who, m.who)
	}
	fmt.Println("sorted as made?", slices.IsSorted(ids))

	slices.Sort(ids)
	fmt.Println("\nsorted as strings, who made each one:")
	for _, s := range ids {
		for _, m := range all {
			if m.id == s {
				fmt.Print(m.who, " ")
			}
		}
	}
	fmt.Println()
	fmt.Println("made in this order:", strings.Join(who, " "))
}
