// A sync.Map works as soon as you declare it. Does an xsync.Map?
package main

import (
	"fmt"
	"sync"

	"github.com/puzpuzpuz/xsync/v4"
)

func main() {
	var std sync.Map
	std.Store("a", 1)
	fmt.Println("sync.Map, declared and used: fine")

	var m xsync.Map[string, int]
	m.Store("a", 1)
	fmt.Println("xsync.Map, declared and used: fine")
}
