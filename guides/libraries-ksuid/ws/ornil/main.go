// A parse with a fallback, the way the README shows it.
package main

import (
	"fmt"

	"github.com/segmentio/ksuid"
)

func main() {
	id := ksuid.ParseOrNil("not a ksuid")
	fmt.Println(id.IsNil(), id)
}
