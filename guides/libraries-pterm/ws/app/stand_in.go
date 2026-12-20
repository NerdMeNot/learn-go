package main

import (
	"atomicgo.dev/keyboard"
	"atomicgo.dev/keyboard/keys"
)

// This file stands in for a person at a keyboard, because the runner that
// recorded this page has none. It is the same trick pterm's own tests use.
// Delete this file and the program waits for real key presses.
func init() {
	go func() {
		for _, k := range []any{keys.Down, keys.Enter, 'y'} {
			keyboard.SimulateKeyPress(k)
		}
	}()
}
