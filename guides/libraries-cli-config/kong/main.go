// tasks with Kong: the command line is a struct, and its tags are the help.
package main

import (
	"fmt"
	"strings"

	"github.com/alecthomas/kong"
)

type AddCmd struct {
	Priority int      `short:"p" default:"1" help:"Priority, from 1 (low) to 3 (high)."`
	Title    []string `arg:"" help:"The task's title."`
}

func (a *AddCmd) Run() error {
	fmt.Printf("added %q with priority %d\n", strings.Join(a.Title, " "), a.Priority)
	return nil
}

type ListCmd struct {
	All bool `help:"Include finished tasks."`
}

func (l *ListCmd) Run() error {
	fmt.Println("listing tasks, all:", l.All)
	return nil
}

var cli struct {
	Add  AddCmd  `cmd:"" help:"Add a task."`
	List ListCmd `cmd:"" help:"List tasks."`
}

func main() {
	ctx := kong.Parse(&cli, kong.Name("tasks"), kong.Description("A small task list."))
	ctx.FatalIfErrorf(ctx.Run())
}
