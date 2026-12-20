package main

import (
	"fmt"
	"os"

	"github.com/projectdiscovery/gologger"
	"github.com/projectdiscovery/gologger/levels"
	"github.com/projectdiscovery/katana/pkg/types"
)

// quiet throws away everything katana would print by itself.
type quiet struct{}

func (quiet) Write([]byte, levels.Level) {}

func list(label, dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%-22s %d entries in the temp folder\n", label, len(entries))
	for _, e := range entries {
		sub, _ := os.ReadDir(dir + "/" + e.Name())
		fmt.Printf("    %s (%d files inside)\n", prefix(e.Name()), len(sub))
	}
}

// prefix keeps the readable part of a random folder name.
func prefix(name string) string {
	for i, r := range name {
		if r >= '0' && r <= '9' {
			return name[:i] + "..."
		}
	}
	return name
}

func main() {
	gologger.DefaultLogger.SetWriter(quiet{})

	// Give the program a temp folder of its own, so we can see what lands in it.
	dir, err := os.MkdirTemp("", "crawl-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	os.Setenv("TMPDIR", dir)

	list("before:", dir)
	crawlerOptions, err := types.NewCrawlerOptions(&types.Options{Strategy: "breadth-first", FieldScope: "rdn"})
	if err != nil {
		panic(err)
	}
	list("after NewCrawlerOptions:", dir)
	crawlerOptions.Close()
	list("after Close:", dir)
}
