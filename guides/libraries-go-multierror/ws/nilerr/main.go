package main

import (
	"fmt"

	"github.com/hashicorp/go-multierror"
)

func collect() error {
	var result *multierror.Error
	// nothing went wrong, so nothing was appended
	return result
}

func appendNil() error {
	var result error
	result = multierror.Append(result, nil)
	return result
}

func wait() error {
	var g multierror.Group
	g.Go(func() error { return nil })
	return g.Wait()
}

func fixed() error {
	var result *multierror.Error
	return result.ErrorOrNil()
}

func main() {
	fmt.Println("collect:   ", collect() != nil)
	fmt.Println("appendNil: ", appendNil() != nil)
	fmt.Println("wait:      ", wait() != nil)
	fmt.Println("fixed:     ", fixed() != nil)
	fmt.Printf("appendNil prints: %q\n", appendNil().Error())
}
