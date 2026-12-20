package main

import "fmt"

// initial returns the first letter of a name.
func initial(name string) string {
	return string(name[0])
}

func main() {
	fmt.Println(initial("ana"))
	fmt.Println(initial(""))
}
