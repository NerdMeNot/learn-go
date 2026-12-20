package main

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

// spin plays the part of the Bubble Tea runtime: it runs the command, feeds
// the message it produces back into Update, and records what View shows.
func spin(keepCmd bool) string {
	s := spinner.New() // the default frames are | / - \
	frames := []string{s.View()}
	cmd := s.Tick
	for range 4 {
		if cmd == nil {
			break
		}
		var next tea.Cmd
		s, next = s.Update(cmd())
		if keepCmd {
			cmd = next
		} else {
			cmd = nil // what `m.spin, _ = m.spin.Update(msg)` does
		}
		frames = append(frames, s.View())
	}
	return strings.Join(frames, " ")
}

func main() {
	fmt.Println("returned command kept:   ", spin(true))
	fmt.Println("returned command dropped:", spin(false))
}
