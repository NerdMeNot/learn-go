package main

import (
	"fmt"
	"sort"
)

type reverse struct {
	sort.Interface
}

func (r reverse) Less(i, j int) bool { return r.Interface.Less(j, i) }

func main() {
	r := reverse{} // the embedded interface was never set
	fmt.Println("embedded interface is nil:", r.Interface == nil)
	sort.Sort(r) // calls r.Len(), promoted from a nil interface
}
