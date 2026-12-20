package main

import (
	"fmt"
	"os"
	"testing"
)

// Logger writes debug lines only when Debug is on.
type Logger struct{ Debug bool }

func (l *Logger) Debugf(format string, args ...any) {
	if !l.Debug {
		return // nothing is formatted, nothing is written
	}
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

func main() {
	log := &Logger{Debug: false} // debug logging is off
	orders := make([]int, 1000)
	for i := range orders {
		orders[i] = 1000 + i // order numbers
	}
	total := 0
	allocs := testing.AllocsPerRun(10, func() {
		for _, id := range orders {
			log.Debugf("processing order %d", id)
			total += id
		}
	})
	fmt.Println("allocations per order:", allocs/float64(len(orders)))
}
