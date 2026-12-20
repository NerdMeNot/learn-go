// A counter written the way Bubble Tea v1 tutorials write it, built against
// Bubble Tea v2 (charm.land/bubbletea/v2).
package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

type model struct{ count int }

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case " ":
			m.count++
		case "q":
			return m, tea.Quit
		}
	}
	return m, nil
}

// v1: View returns a string.
func (m model) View() string {
	return fmt.Sprintf("pressed space %d times\n", m.count)
}

func main() {
	if _, err := tea.NewProgram(model{}).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
