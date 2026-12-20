// Decode 100 documents of 1 MB each, keep only the short id from each one,
// and see how much memory is still in use after a garbage collection.
package main

import (
	"encoding/json"
	"fmt"
	"runtime"
	"strings"

	"github.com/bytedance/sonic"
)

type doc struct {
	ID   string `json:"id"`
	Body string `json:"body"`
}

func heapMB() int {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int(m.HeapAlloc >> 20)
}

func try(name string, unmarshal func([]byte, any) error) {
	before := heapMB()
	var ids []string
	for i := range 100 {
		raw := fmt.Appendf(nil, `{"id": "order-%03d", "body": "%s"}`, i, strings.Repeat("x", 1<<20))
		var d doc
		if err := unmarshal(raw, &d); err != nil {
			panic(err)
		}
		ids = append(ids, d.ID)
	}
	fmt.Printf("%-24s kept %d ids like %q   still in memory: %3d MB\n", name, len(ids), ids[0], max(0, heapMB()-before))
	runtime.KeepAlive(ids)
}

func main() {
	try("encoding/json", json.Unmarshal)
	try("sonic.Unmarshal", sonic.Unmarshal)
	try("sonic, CopyString: true", sonic.Config{CopyString: true}.Froze().Unmarshal)
}
