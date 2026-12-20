package main

import (
	"fmt"
	"reflect"
	"slices"
)

type Contact struct {
	Name string
	Tags []string
}

func equal(a, b Contact) bool {
	return a.Name == b.Name && slices.Equal(a.Tags, b.Tags)
}

func main() {
	a := Contact{Name: "Ana", Tags: []string{"family"}}
	b := Contact{Name: "Ana", Tags: []string{"family"}}
	fmt.Println("equal:", equal(a, b))
	fmt.Println("reflect.DeepEqual:", reflect.DeepEqual(a, b))
}
