// Command empty builds a form whose only group has no fields, which is
// what you get when every question is skipped by a flag.
package main

import (
	"fmt"

	"charm.land/huh/v2"
)

func main() {
	var fields []huh.Field // filled in only when a question applies; nothing applies today

	form := huh.NewForm(huh.NewGroup(fields...))
	err := form.WithAccessible(true).Run()
	fmt.Println("finished, err =", err)
}
