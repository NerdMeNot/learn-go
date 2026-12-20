// The Kotlin habit: add a method to String with an extension function.
package main

import (
	"fmt"
	"strings"
)

func (s string) Shout() string { return strings.ToUpper(s) + "!" }

func main() {
	fmt.Println("hello".Shout())
}
