package main

import (
	"fmt"
	"io"
)

// Logger's Write forgets the byte count that io.Writer's Write returns.
type Logger struct{ lines []string }

func (l *Logger) Write(p []byte) error {
	l.lines = append(l.lines, string(p))
	return nil
}

// Celsius has String, but on the pointer type only.
type Celsius float64

func (c *Celsius) String() string { return fmt.Sprintf("%.1f°C", float64(*c)) }

// Compile-time checks: each line says "this type must satisfy this
// interface", next to the type, before any caller needs it.
var (
	_ io.Writer    = (*Logger)(nil)
	_ fmt.Stringer = Celsius(0)
)

func main() {}
