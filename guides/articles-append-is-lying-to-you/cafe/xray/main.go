// The same program as ./lunch, with x-ray glasses on. After each step it prints every slice:
// its length, its capacity, and the memory underneath. What the slice can see is inside the
// brackets. What's in the rest of its memory is printed after them.
package main

import (
	"fmt"
	"strings"

	"example.com/cafe/menu"
)

func main() {
	lunch := menu.Read("lunch.txt")
	fmt.Println(`lunch := menu.Read("lunch.txt")`)
	xray("lunch", lunch)

	vegetarian := append(lunch, "mushroom risotto")
	fmt.Println("\n" + `vegetarian := append(lunch, "mushroom risotto")`)
	xray("lunch", lunch)
	xray("vegetarian", vegetarian)

	everyoneElse := append(lunch, "roast chicken")
	fmt.Println("\n" + `everyoneElse := append(lunch, "roast chicken")`)
	xray("lunch", lunch)
	xray("vegetarian", vegetarian)
	xray("everyoneElse", everyoneElse)
}

func xray(name string, s []string) {
	all := s[:cap(s)] // every slot this slice has, including the ones past its end
	line := fmt.Sprintf("  %-12s  len %d  cap %d  [ %s ]", name, len(s), cap(s), strings.Join(s, " | "))
	for _, dish := range all[len(s):] {
		if dish == "" {
			dish = "(empty)"
		}
		line += "  " + dish
	}
	fmt.Println(line)
}
