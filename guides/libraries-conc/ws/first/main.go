// Three tasks panic. What does Wait give you?
package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/sourcegraph/conc"
	"github.com/sourcegraph/conc/panics"
	"github.com/sourcegraph/conc/pool"
)

var errDisk = errors.New("disk on fire")

func main() {
	func() {
		defer func() {
			r := recover()
			_, isError := r.(error)
			fmt.Printf("pool: recovered a %T, is it an error? %v\n", r, isError)
			fmt.Println("pool: its Value is:", r.(*panics.Recovered).Value)
		}()
		p := pool.New()
		p.Go(func() { panic(errDisk) })
		p.Go(func() { time.Sleep(50 * time.Millisecond); panic("second panic") })
		p.Go(func() { time.Sleep(100 * time.Millisecond); panic("third panic") })
		p.Wait()
	}()

	var wg conc.WaitGroup
	wg.Go(func() { panic(errDisk) })
	err := wg.WaitAndRecover().AsError()
	fmt.Println("WaitAndRecover, errors.Is(err, errDisk):", errors.Is(err, errDisk))
}
