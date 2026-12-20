// Reads a month of price lists and keeps the first line of each one: the day's special.
package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"slices"
)

func firstLine(data []byte, how string) []byte {
	line, _, _ := bytes.Cut(data, []byte("\n"))
	switch how {
	case "clip":
		return slices.Clip(line)
	case "clone":
		return bytes.Clone(line)
	}
	return line
}

func main() {
	how := "as is"
	if len(os.Args) > 1 {
		how = os.Args[1]
	}

	var specials [][]byte
	text := 0
	for day := 1; day <= 30; day++ {
		data, err := os.ReadFile(fmt.Sprintf("prices/day-%02d.csv", day))
		if err != nil {
			panic(err)
		}
		special := firstLine(data, how)
		specials = append(specials, special)
		text += len(special)
	}

	runtime.GC() // take the rubbish out first, so we only count what can't be thrown away
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("first special:  %s\n", specials[0])
	fmt.Printf("we kept:        %d specials, %d bytes of text\n", len(specials), text)
	fmt.Printf("memory in use:  %d MB\n", (m.HeapAlloc+1<<19)>>20)
	runtime.KeepAlive(specials)
}
