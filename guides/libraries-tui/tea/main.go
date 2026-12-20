// Command tasks is a Bubble Tea program: move through the task list with the
// arrow keys or j and k, mark a task done with space, quit with q.
package main

import (
	"fmt"
	"os"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type keyMap struct{ Up, Down, Toggle, Quit key.Binding }

func (k keyMap) ShortHelp() []key.Binding  { return []key.Binding{k.Up, k.Down, k.Toggle, k.Quit} }
func (k keyMap) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }

var keys = keyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:   key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Toggle: key.NewBinding(key.WithKeys("space"), key.WithHelp("space", "done")),
	Quit:   key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
}

var cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5F87")).Bold(true)

// model is the whole state of the program. Update returns a new one; View
// draws it. Nothing else changes what is on the screen.
type model struct {
	tasks  []Task
	cursor int
	bar    progress.Model
	help   help.Model
}

func newModel() model {
	return model{
		tasks: append([]Task(nil), tasks...),
		bar:   progress.New(progress.WithWidth(30), progress.WithFillCharacters('#', '.')),
		help:  help.New(),
	}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, keys.Up):
			m.cursor = max(m.cursor-1, 0)
		case key.Matches(msg, keys.Down):
			m.cursor = min(m.cursor+1, len(m.tasks)-1)
		case key.Matches(msg, keys.Toggle):
			t := &m.tasks[m.cursor]
			if t.Status == "done" {
				t.Status = "todo"
			} else {
				t.Status = "done"
			}
		}
	}
	return m, nil
}

func (m model) done() int {
	n := 0
	for _, t := range m.tasks {
		if t.Status == "done" {
			n++
		}
	}
	return n
}

func (m model) View() tea.View {
	var b strings.Builder
	for i, t := range m.tasks {
		mark, line := " ", fmt.Sprintf("[%s] %-20s %s", map[bool]string{true: "x", false: " "}[t.Status == "done"], t.Title, t.Status)
		if i == m.cursor {
			mark, line = ">", cursorStyle.Render(line)
		}
		fmt.Fprintf(&b, "%s %s\n", mark, line)
	}
	fmt.Fprintf(&b, "\n%s %d/%d done\n\n%s\n", m.bar.ViewAs(float64(m.done())/float64(len(m.tasks))), m.done(), len(m.tasks), m.help.View(keys))
	return tea.NewView(b.String())
}

func main() {
	final, err := tea.NewProgram(newModel()).Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "tasks:", err)
		os.Exit(1)
	}
	fmt.Printf("%d of %d tasks done\n", final.(model).done(), len(tasks))
}
