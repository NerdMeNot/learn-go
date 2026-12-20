// Time encoding/json against sonic.ConfigStd on four payloads. Best of three, each way.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/bytedance/sonic"
)

type Item struct {
	SKU   string  `json:"sku"`
	Name  string  `json:"name"`
	Qty   int     `json:"qty"`
	Price float64 `json:"price"`
}

type Article struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func nsPerOp(f func()) float64 {
	best := 0.0
	for range 3 {
		r := testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				f()
			}
		})
		if ns := float64(r.T.Nanoseconds()) / float64(r.N); best == 0 || ns < best {
			best = ns
		}
	}
	return best
}

func verdict(std, snc float64) string {
	switch {
	case std/snc >= 1.15:
		return fmt.Sprintf("%.1fx faster", std/snc)
	case snc/std >= 1.15:
		return fmt.Sprintf("%.1fx slower", snc/std)
	}
	return "about the same"
}

func row(name, op string, std, snc float64) {
	fmt.Printf("%-18s %-6s %8.1f µs %8.1f µs   %s\n", name, op, std/1000, snc/1000, verdict(std, snc))
}

func compare[T any](name string, v T) {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	row(name, "read",
		nsPerOp(func() { var t T; json.Unmarshal(data, &t) }),
		nsPerOp(func() { var t T; sonic.ConfigStd.Unmarshal(data, &t) }))
	row("", "write",
		nsPerOp(func() { json.Marshal(v) }),
		nsPerOp(func() { sonic.ConfigStd.Marshal(v) }))
}

func main() {
	items := make([]Item, 2000)
	for i := range items {
		items[i] = Item{SKU: fmt.Sprintf("sku-%04d", i), Name: "enamel mug", Qty: i, Price: 12.5}
	}
	var untyped any
	data, _ := json.Marshal(items)
	json.Unmarshal(data, &untyped)

	fmt.Printf("%-25s %11s %11s   %s\n", "", "encoding/json", "sonic", "sonic was")
	compare("one small struct", items[0])
	compare("2,000 structs", items)
	compare("same, as any", untyped)
	compare("one 110 KB string", Article{Title: "notes", Body: strings.Repeat("The quick brown fox jumps over the lazy dog. ", 2500)})
}
