// Make some IDs, take one apart, and ask whether they sort in the order we made them.
package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/rs/xid"
)

func main() {
	var ids []xid.ID
	for range 4 {
		ids = append(ids, xid.New())
	}
	time.Sleep(1100 * time.Millisecond)
	for range 4 {
		ids = append(ids, xid.New())
	}

	var strs []string
	for i, id := range ids {
		fmt.Println(id, "counter", id.Counter())
		strs = append(strs, id.String())
		if i == 3 {
			fmt.Println("... a little over a second passes ...")
		}
	}
	fmt.Println("sorted as generated?", slices.IsSorted(strs))

	id := ids[0]
	fmt.Println()
	fmt.Println("taking the first one apart:")
	fmt.Println("  length    ", len(id.String()), "characters,", len(id.Bytes()), "bytes")
	fmt.Println("  time      ", id.Time().UTC().Format("2006-01-02 15:04:05"), "UTC")
	fmt.Println("  machine   ", hex.EncodeToString(id.Machine()))
	fmt.Println("  pid       ", id.Pid(), "(this process is", os.Getpid(), ")")
	fmt.Println("  counter   ", id.Counter())
	fmt.Println("the clock says now:", time.Now().UTC().Format("2006-01-02 15:04:05"), "UTC")
}
