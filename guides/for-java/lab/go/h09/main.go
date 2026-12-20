// The Java habit: try-with-resources closes each resource at the end of its block.
package main

import "fmt"

type Res struct{ name string }

func open(name string) *Res { fmt.Println("open", name); return &Res{name} }
func (r *Res) Close()       { fmt.Println("close", r.name) }

func main() {
	for _, n := range []string{"a", "b", "c"} {
		r := open(n)
		defer r.Close()
		fmt.Println("use", r.name)
	}
	fmt.Println("loop done")
}
