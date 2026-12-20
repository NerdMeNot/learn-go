// The same tool, with two lines added to `db` so that a misspelled subcommand is an error.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{Use: "ship"}

	db := &cobra.Command{
		Use:   "db",
		Short: "Work with the database",
		Args:  cobra.NoArgs,
		RunE:  func(cmd *cobra.Command, args []string) error { return cmd.Help() },
	}
	db.AddCommand(&cobra.Command{
		Use:   "migrate",
		Short: "Apply pending migrations",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("applied 3 migrations")
			return nil
		},
	})

	root.AddCommand(db)
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
