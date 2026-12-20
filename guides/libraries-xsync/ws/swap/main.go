// Swap on a sync.Map next to LoadAndStore on an xsync.Map, for a key that isn't there yet.
package main

import (
	"fmt"
	"sync"

	"github.com/puzpuzpuz/xsync/v4"
)

func main() {
	var std sync.Map
	previous, loaded := std.Swap("limit", 10)
	fmt.Printf("sync.Map.Swap:           previous=%v loaded=%v\n", previous, loaded)

	m := xsync.NewMap[string, int]()
	previous2, loaded2 := m.LoadAndStore("limit", 10)
	fmt.Printf("xsync.Map.LoadAndStore:  previous=%v loaded=%v\n", previous2, loaded2)

	previous2, loaded2 = m.LoadAndStore("limit", 20)
	fmt.Printf("and again:               previous=%v loaded=%v\n", previous2, loaded2)
}
