package main

import (
	"bytes"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// press is the message Bubble Tea sends for one key.
func press(k string) tea.KeyPressMsg {
	switch k {
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "space":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	}
	return tea.KeyPressMsg{Code: rune(k[0]), Text: k}
}

// TestUpdate drives the model with messages, as the runtime would, and logs
// each View without its escape codes.
func TestUpdate(t *testing.T) {
	var m tea.Model = newModel()
	for _, k := range []string{"down", "down", "space", "j", "space"} {
		m, _ = m.Update(press(k))
		t.Logf("after %q:\n%s", k, ansi.Strip(m.View().Content))
	}
	if got := m.(model).done(); got != 3 {
		t.Errorf("done = %d, want 3", got)
	}
}

// TestProgram runs the real program loop on scripted input, with no terminal.
func TestProgram(t *testing.T) {
	var out bytes.Buffer
	p := tea.NewProgram(newModel(),
		tea.WithInput(strings.NewReader("jj jq")),
		tea.WithOutput(&out),
		tea.WithWindowSize(60, 12),
		tea.WithoutSignals())
	final, err := p.Run()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("done: %d; the program wrote %d bytes, %d of them escape codes:\n%q",
		final.(model).done(), out.Len(), out.Len()-len(ansi.Strip(out.String())), out.String())
	if got := final.(model).done(); got != 2 {
		t.Errorf("done = %d, want 2", got)
	}
}
