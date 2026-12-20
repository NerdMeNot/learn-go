package main

import (
	"fmt"
	"runtime"
	"weak"
)

type Image struct {
	Name   string
	Pixels []byte
}

func main() {
	img := &Image{"logo", make([]byte, 1<<20)}
	w := weak.Make(img) // does not keep img alive
	w2 := weak.Make(img)

	fmt.Println("while img is in use, Value() is img:", w.Value() == img)
	runtime.KeepAlive(img) // img is used up to here
	img = nil              // the last strong pointer is gone

	// Collection is up to the runtime. runtime.GC() runs one now, which is the only
	// reason this output is the same on every run.
	runtime.GC()
	fmt.Println("after a GC, Value():", w.Value())
	fmt.Println("two weak pointers made from img still equal:", w == w2)
}
