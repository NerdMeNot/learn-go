// Flip one byte of a serialized bitmap and see what ReadFrom and Validate make of it.
package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"

	"github.com/RoaringBitmap/roaring/v2"
)

func main() {
	rb := roaring.New()
	rb.AddRange(0, 70_000)
	for id := uint32(200_000); id < 200_000+3000; id += 3 {
		rb.Add(id)
	}
	rb.RunOptimize()
	good, err := rb.ToBytes()
	if err != nil {
		panic(err)
	}
	fmt.Printf("a valid bitmap of %d ids is %d bytes\n", rb.GetCardinality(), len(good))

	r := rand.New(rand.NewPCG(7, 7))
	counts := map[string]int{}
	var example string
	for range 2000 {
		bad := bytes.Clone(good)
		bad[r.IntN(len(bad))] ^= 1 << r.UintN(8)
		result, detail := try(bad)
		counts[result]++
		if result == "read fine, Validate says no" && example == "" {
			example = detail
		}
	}
	for _, k := range []string{"ReadFrom returned an error", "read fine, Validate says no", "read fine and valid", "panic"} {
		fmt.Printf("%-30s %4d\n", k, counts[k])
	}
	fmt.Println("one Validate message:", example)
}

func try(data []byte) (result, detail string) {
	defer func() {
		if p := recover(); p != nil {
			result, detail = "panic", fmt.Sprint(p)
		}
	}()
	got := roaring.New()
	if _, err := got.ReadFrom(bytes.NewReader(data)); err != nil {
		return "ReadFrom returned an error", err.Error()
	}
	if err := got.Validate(); err != nil {
		return "read fine, Validate says no", err.Error()
	}
	return "read fine and valid", ""
}
