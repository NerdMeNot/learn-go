package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/hashicorp/go-multierror"
)

func main() {
	_, err := os.Open("/tmp/missing.conf")
	fmt.Println("plain:  ", errors.Is(err, os.ErrNotExist))

	wrapped := fmt.Errorf("loading config: %w", err)
	fmt.Println("wrapped:", errors.Is(wrapped, os.ErrNotExist))

	var result error
	result = multierror.Append(result, err)
	result = multierror.Prefix(result, "loading config:")
	fmt.Println("Prefix: ", errors.Is(result, os.ErrNotExist))
	fmt.Print(result)

	fmt.Println("single:", errors.Is(multierror.Prefix(err, "loading config:"), os.ErrNotExist))
}
