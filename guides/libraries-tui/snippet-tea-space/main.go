// The v1-style counter with View fixed for v2, run on scripted input: three
// presses of the space bar, then q.
package main

import (
	"fmt"
	"io"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type model struct{ count int }

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case " ": // what v1 tutorials match for the space bar
			m.count++
		case "q":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	return tea.NewView(fmt.Sprintf("pressed space %d times", m.count))
}

func main() {
	p := tea.NewProgram(model{}, tea.WithInput(strings.NewReader("   q")), tea.WithOutput(io.Discard))
	final, err := p.Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(final.View().Content)
	fmt.Printf("the space bar's String() in v2: %q\n", tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}.String())
}
