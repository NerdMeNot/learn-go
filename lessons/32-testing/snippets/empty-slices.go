package main

import (
	"fmt"
	"reflect"
	"slices"
)

func main() {
	// nil: nothing was ever appended
	var got []string
	// empty, but not nil
	want := []string{}

	fmt.Println(got, want)
	fmt.Println("reflect.DeepEqual:", reflect.DeepEqual(got, want))
	fmt.Println("slices.Equal:     ", slices.Equal(got, want))
}
