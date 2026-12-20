package main

import (
	"fmt"

	"github.com/apache/arrow-go/v18/arrow/array"
	"github.com/apache/arrow-go/v18/arrow/memory"
)

func main() {
	// A checked allocator counts every byte handed out and not yet given back.
	mem := memory.NewCheckedAllocator(memory.NewGoAllocator())

	b := array.NewInt64Builder(mem)
	b.AppendValues([]int64{10, 20, 30}, nil)
	fmt.Println("builder holds", mem.CurrentAlloc(), "bytes")

	arr := b.NewArray()
	b.Release()
	fmt.Println("builder released, array alive:", mem.CurrentAlloc(), "bytes", arr)

	arr.Release()
	fmt.Println("array released:", mem.CurrentAlloc(), "bytes")

	// Now the same thing again, and this time we forget the last Release.
	b = array.NewInt64Builder(mem)
	b.AppendValues([]int64{10, 20, 30}, nil)
	arr = b.NewArray()
	b.Release()
	_ = arr
	fmt.Println("forgot arr.Release():", mem.CurrentAlloc(), "bytes still counted")
}
