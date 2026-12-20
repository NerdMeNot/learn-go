package main

import (
	"fmt"

	"github.com/emirpasic/gods/lists/arraylist"
	arraylist2 "github.com/emirpasic/gods/v2/lists/arraylist"
)

func main() {
	old := arraylist.New("a", "b", "c")
	fmt.Println("v1: size", old.Size(), "Contains(nil)", old.Contains(nil), "IndexOf(nil)", old.IndexOf(nil))

	names := arraylist2.New("ada", "grace", "edsger")
	fmt.Println("v2: size", names.Size(), `Contains("")`, names.Contains(""), `IndexOf("")`, names.IndexOf(""))

	// "Find it, then remove it" for something that isn't there.
	if i := names.IndexOf(""); i >= 0 {
		names.Remove(i)
		fmt.Println("removed index", i)
	}
	fmt.Println("v2: size", names.Size(), names.Values())
}
