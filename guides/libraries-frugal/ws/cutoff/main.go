package main

import (
	"fmt"
	"runtime"

	"github.com/cloudwego/frugal"
)

type Order struct {
	ID    int64   `frugal:"1,default,i64"`
	Lines []int64 `frugal:"2,default,list<i64>"`
}

func decode(label string, b []byte) {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	defer func() {
		p := recover()
		runtime.ReadMemStats(&after)
		mb := (after.TotalAlloc - before.TotalAlloc) / 1_000_000
		if p != nil {
			fmt.Printf("%s: PANIC: %v (allocated %d MB)\n", label, p, mb)
		}
	}()
	_, err := frugal.DecodeObject(b, &Order{})
	fmt.Printf("%s: err=%v\n", label, err)
}

func main() {
	whole := &Order{ID: 42, Lines: []int64{1, 2, 3}}
	buf := make([]byte, frugal.EncodedSize(whole))
	if _, err := frugal.EncodeObject(buf, nil, whole); err != nil {
		panic(err)
	}
	decode("whole message", buf)
	decode("cut off early", buf[:8])

	// Eight bytes: field 2 is a list of i64 with 10,000,000
	// entries. Then nothing.
	decode("a big promise", []byte{0x0f, 0, 2, 0x0a, 0x00, 0x98, 0x96, 0x80})
}
