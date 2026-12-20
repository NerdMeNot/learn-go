// The shop's product page, and a cache in front of its database, built up one
// version at a time. Each version lives in its own file and registers the
// scenario that tests it: go run . <scenario>.
package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
)

var db *DB

var scenarios = map[string]func(){}

func main() {
	run, ok := scenarios[os.Args[len(os.Args)-1]]
	if !ok {
		fmt.Println("scenarios:", slices.Sorted(maps.Keys(scenarios)))
		os.Exit(2)
	}
	run()
}
