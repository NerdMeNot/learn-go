package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	ages := map[string]int{"ana": 30, "bo": 25}
	ages["cy"] = 41

	fmt.Println("ana:", ages["ana"])
	fmt.Println("zed:", ages["zed"]) // a missing key gives the zero value

	age, ok := ages["zed"] // "comma ok": was it there?
	fmt.Println("zed there?", ok, age)

	delete(ages, "bo")
	fmt.Println("len:", len(ages))

	for _, name := range slices.Sorted(maps.Keys(ages)) {
		fmt.Println(name, ages[name])
	}
}
