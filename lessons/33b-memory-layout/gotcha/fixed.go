package main

import (
	"fmt"
	"runtime"
	"slices"
)

// load stands in for os.ReadFile: a 1 MiB file, read whole.
func load(i int) []byte {
	data := make([]byte, 1<<20)
	for j := range data {
		data[j] = byte(i + j)
	}
	return data
}

// header returns the first 64 bytes of a file: all the program keeps.
func header(i int) []byte {
	data := load(i)
	return slices.Clone(data[:64]) // a 64-byte copy: the 1 MiB can be freed
}

func kept(mb uint64) string {
	if mb < 1 {
		return "under 1 MB"
	}
	return fmt.Sprintf("%d MB or more", mb/10*10)
}

func main() {
	var headers [][]byte
	for i := range 100 {
		headers = append(headers, header(i))
	}
	runtime.GC() // collect whatever is garbage now
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Println("headers kept:", len(headers), "x", len(headers[0]), "bytes")
	fmt.Println("live heap:", kept(m.HeapAlloc>>20))
}
