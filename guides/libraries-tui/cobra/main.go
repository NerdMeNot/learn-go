// Command tasks lists tasks, filtered by status, with shell completion for
// its subcommands and for the values of --status.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{Use: "tasks", Short: "Keep a list of tasks"}

	var status string
	list := &cobra.Command{
		Use:   "list",
		Short: "List the tasks",
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, t := range tasks {
				if status == "" || t.Status == status {
					fmt.Printf("%d %s (%s)\n", t.ID, t.Title, t.Status)
				}
			}
			return nil
		},
	}
	list.Flags().StringVar(&status, "status", "", "only tasks with this status")
	// The values the shell offers after --status, with a description each.
	list.RegisterFlagCompletionFunc("status", func(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
		return []cobra.Completion{
			cobra.CompletionWithDesc("done", "finished"),
			cobra.CompletionWithDesc("todo", "not started"),
			cobra.CompletionWithDesc("late", "past its date"),
		}, cobra.ShellCompDirectiveNoFileComp
	})
	root.AddCommand(list)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
