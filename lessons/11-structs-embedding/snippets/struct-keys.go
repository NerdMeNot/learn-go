package main

import "fmt"

type Contact struct {
	Name  string
	Phone string
}

func main() {
	calls := []Contact{
		{"Ana", "555-0101"},
		{"Bo", "555-0202"},
		{"Ana", "555-0101"},
	}

	seen := map[Contact]bool{}
	for _, c := range calls {
		fmt.Println(c.Name, "called before:", seen[c])
		seen[c] = true
	}
}
