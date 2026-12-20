package main

import (
	"fmt"
	"runtime"
	"strings"
)

var codes []string

func inUseMB() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc >> 20
}

// trackingCode returns the text before the first comma of a long line.
func trackingCode(line string) string {
	code, _, _ := strings.Cut(line, ",")
	return code
}

func main() {
	for i := range 50 {
		line := fmt.Sprintf("PK-%03d,", i) + strings.Repeat("x", 1<<20) // a 1 MiB line
		codes = append(codes, trackingCode(line))
	}
	fmt.Println("kept:", len(codes), "codes like", codes[0])
	fmt.Println("50 MB or more in use:", inUseMB() >= 50)

	for i, code := range codes {
		codes[i] = strings.Clone(code) // a copy of 6 bytes; the line can go
	}
	fmt.Println("after strings.Clone, under 1 MB:", inUseMB() < 1)
}
