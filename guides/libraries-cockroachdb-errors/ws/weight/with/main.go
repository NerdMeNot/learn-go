package main

import (
	"fmt"

	"github.com/cockroachdb/errors"
)

func main() {
	err := errors.Wrap(errors.New("disk full"), "saving")
	fmt.Println(err)
}
