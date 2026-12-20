// Command tasks prints the task list as a Lip Gloss table, then one styled
// line written five ways: with fmt, with lipgloss.Println, and through a
// colorprofile.Writer forced to each colour profile.
package main

import (
	"fmt"
	"os"
	"strconv"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/charmbracelet/colorprofile"
)

var (
	header = lipgloss.NewStyle().Bold(true).Padding(0, 1)
	cell   = lipgloss.NewStyle().Padding(0, 1)
	status = map[string]lipgloss.Style{
		"done": cell.Foreground(lipgloss.Color("#04B575")),
		"late": cell.Foreground(lipgloss.Color("#FF5F87")).Bold(true),
		"todo": cell,
	}
)

func main() {
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		Headers("ID", "STATUS", "TITLE", "PRI").
		StyleFunc(func(row, col int) lipgloss.Style {
			switch {
			case row == table.HeaderRow:
				return header
			case col == 1:
				return status[tasks[row].Status]
			case col == 0 || col == 3:
				return cell.Align(lipgloss.Right)
			}
			return cell
		})
	for _, task := range tasks {
		t.Row(strconv.Itoa(task.ID), task.Status, task.Title, strconv.Itoa(task.Priority))
	}
	lipgloss.Println(t) // downsampled to what standard output supports

	line := status["late"].Render("2 late")
	fmt.Println("fmt.Println:     ", line)
	lipgloss.Println("lipgloss.Println:", line)
	for _, p := range []colorprofile.Profile{colorprofile.TrueColor, colorprofile.ANSI256, colorprofile.ANSI, colorprofile.ASCII, colorprofile.NoTTY} {
		w := &colorprofile.Writer{Forward: os.Stdout, Profile: p}
		fmt.Fprintf(w, "%-17s %s\n", p.String()+":", line)
	}
}
