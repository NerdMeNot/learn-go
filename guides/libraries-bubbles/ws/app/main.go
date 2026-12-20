package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

var steps = []string{"check config", "build image", "upload", "restart"}

type stepDone struct{}

type model struct {
	input textinput.Model
	spin  spinner.Model
	bar   progress.Model
	name  string
	done  int
}

func newModel() model {
	in := textinput.New()
	in.Placeholder = "service name"
	in.Focus()
	return model{
		input: in,
		spin:  spinner.New(spinner.WithSpinner(spinner.Dot)),
		bar:   progress.New(progress.WithWidth(20)),
	}
}

func (m model) Init() tea.Cmd { return textinput.Blink }

func work() tea.Cmd {
	return tea.Tick(200*time.Millisecond, func(time.Time) tea.Msg { return stepDone{} })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "enter":
			if m.name == "" && m.input.Value() != "" {
				m.name = m.input.Value()
				return m, tea.Batch(m.spin.Tick, work())
			}
		}
	case stepDone:
		m.done++
		cmds = append(cmds, m.bar.SetPercent(float64(m.done)/float64(len(steps))))
		if m.done < len(steps) {
			cmds = append(cmds, work())
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	cmds = append(cmds, cmd)
	m.spin, cmd = m.spin.Update(msg)
	cmds = append(cmds, cmd)
	m.bar, cmd = m.bar.Update(msg)
	cmds = append(cmds, cmd)

	if m.done == len(steps) && !m.bar.IsAnimating() {
		return m, tea.Quit
	}
	return m, tea.Batch(cmds...)
}

func (m model) View() tea.View {
	var b strings.Builder
	if m.name == "" {
		fmt.Fprintf(&b, "Deploy which service?\n%s\n", m.input.View())
		return tea.NewView(b.String())
	}
	fmt.Fprintf(&b, "Deploying %s\n", m.name)
	for i, s := range steps {
		switch {
		case i < m.done:
			fmt.Fprintf(&b, "  ✓ %s\n", s)
		case i == m.done:
			fmt.Fprintf(&b, "  %s%s\n", m.spin.View(), s)
		default:
			fmt.Fprintf(&b, "    %s\n", s)
		}
	}
	fmt.Fprintf(&b, "%s\n", m.bar.View())
	return tea.NewView(b.String())
}

func main() {
	// A page can't show a terminal moving, so this run has no renderer:
	// the program does all its work and we print the last screen it drew.
	p := tea.NewProgram(newModel(),
		tea.WithInput(strings.NewReader("api\r")),
		tea.WithoutRenderer(),
	)
	last, err := p.Run()
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
	fmt.Print(last.View().Content)
}
