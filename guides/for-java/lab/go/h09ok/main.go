// The Go way: put the body of the loop in a function, so defer runs each time.
package main

import "fmt"

type Res struct{ name string }

func open(name string) *Res { fmt.Println("open", name); return &Res{name} }
func (r *Res) Close()       { fmt.Println("close", r.name) }

func useOne(n string) {
	r := open(n)
	defer r.Close()
	fmt.Println("use", r.name)
}

func main() {
	for _, n := range []string{"a", "b", "c"} {
		useOne(n)
	}
	fmt.Println("loop done")
}
