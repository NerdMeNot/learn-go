package main

import (
	"errors"
	"fmt"

	"github.com/hashicorp/go-multierror"
)

func main() {
	base := multierror.Append(nil, errors.New("disk full"))

	reportA := multierror.Append(base, errors.New("db: timeout"))
	reportB := multierror.Append(base, errors.New("cache: miss"))

	fmt.Println("base:   ", len(base.Errors), "errors")
	fmt.Println("reportA:", len(reportA.Errors), "errors")
	fmt.Println("reportB:", len(reportB.Errors), "errors")
	fmt.Println("same value:", base == reportA && reportA == reportB)
	fmt.Print(reportA)
}
