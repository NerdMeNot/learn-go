package main

import "fmt"

type Resource struct{ name string }

func open(name string) *Resource {
	fmt.Println("open", name)
	return &Resource{name: name}
}

func (r *Resource) Close() { fmt.Println("close", r.name) }

// The Go way: give each iteration its own function, so its defer runs at the end
// of that iteration.
func processOne(name string) {
	r := open(name)
	defer r.Close()
	fmt.Println("work", name)
}

func main() {
	for _, name := range []string{"a", "b", "c"} {
		processOne(name)
	}
	fmt.Println("loop done")
}
