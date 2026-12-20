package main

import (
	"fmt"

	"github.com/dlclark/regexp2/v2"
)

func main() {
	re := regexp2.MustCompile(`\d+`, 0)
	ok, _ := re.MatchString("42")
	fmt.Println(ok)
}
