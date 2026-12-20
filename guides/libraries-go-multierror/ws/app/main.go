package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/hashicorp/go-multierror"
)

var (
	errCache = errors.New("cache: still has unsaved entries")
	errDB    = errors.New("db: connection already closed")
)

// shutdown runs every clean-up step. A failed step does not stop the rest.
func shutdown() error {
	var result error
	if err := flushCache(); err != nil {
		result = multierror.Append(result, err)
	}
	if err := closeDB(); err != nil {
		result = multierror.Append(result, err)
	}
	if err := os.Remove("/tmp/app.lock"); err != nil {
		result = multierror.Append(result, err)
	}
	return result
}

func flushCache() error { return errCache }
func closeDB() error    { return errDB }

// shutdownJoin is the same function with the standard library.
func shutdownJoin() error {
	var errs []error
	for _, step := range []func() error{flushCache, closeDB, func() error { return os.Remove("/tmp/app.lock") }} {
		if err := step(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func main() {
	err := shutdown()
	fmt.Printf("multierror:\n%v", err)
	fmt.Println("is errDB:", errors.Is(err, errDB))
	fmt.Println("is ErrNotExist:", errors.Is(err, os.ErrNotExist))

	var merr *multierror.Error
	if errors.As(err, &merr) {
		fmt.Println("how many:", len(merr.Errors))
	}

	fmt.Printf("\nerrors.Join:\n%v\n", shutdownJoin())
}
