// A tool with a nested command: `ship db migrate`. `db` only exists to hold `migrate`.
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
