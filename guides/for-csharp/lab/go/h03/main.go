package main

import "fmt"

type Resource struct{ name string }

func open(name string) *Resource {
	fmt.Println("open", name)
	return &Resource{name: name}
}

func (r *Resource) Close() { fmt.Println("close", r.name) }

// defer is the nearest thing to `using`, but it runs when the function returns,
// not when the loop body ends.
func process(names []string) {
	for _, name := range names {
		r := open(name)
		defer r.Close()
		fmt.Println("work", name)
	}
	fmt.Println("loop done")
}

func main() {
	process([]string{"a", "b", "c"})
}
