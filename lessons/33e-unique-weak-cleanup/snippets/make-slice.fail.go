package main

import (
	"fmt"
	"unique"
)

func main() {
	h := unique.Make([]string{"env", "prod"}) // a slice can't be compared, so it can't be interned
	fmt.Println(h.Value())
}
