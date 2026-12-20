// tasks with Cobra: a command tree, POSIX-style flags from spf13/pflag, and
// generated help.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{
		Use:   "tasks",
		Short: "A small task list",
	}

	var priority int
	add := &cobra.Command{
		Use:   "add <title>...",
		Short: "Add a task",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("added %q with priority %d\n", strings.Join(args, " "), priority)
			return nil
		},
	}
	add.Flags().IntVarP(&priority, "priority", "p", 1, "priority, from 1 (low) to 3 (high)")

	var all bool
	list := &cobra.Command{
		Use:   "list",
		Short: "List tasks",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("listing tasks, all:", all)
		},
	}
	list.Flags().BoolVar(&all, "all", false, "include finished tasks")

	root.AddCommand(add, list)
	if err := root.Execute(); err != nil {
		os.Exit(1) // Cobra has already printed the error and the usage
	}
}
