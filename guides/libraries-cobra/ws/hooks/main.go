// The root command has a production guard in PersistentPreRunE. Later, someone gave
// `db` a PersistentPreRun of its own. The same command is run with and without
// cobra.EnableTraverseRunHooks.
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func newShip() *cobra.Command {
	var env string
	var yes bool

	root := &cobra.Command{
		Use:          "ship",
		SilenceUsage: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if env == "prod" && !yes {
				return errors.New("this is prod. Pass --yes if you mean it")
			}
			return nil
		},
	}
	root.PersistentFlags().StringVar(&env, "env", "staging", "which environment")
	root.PersistentFlags().BoolVar(&yes, "yes", false, "allow changes to prod")

	deploy := &cobra.Command{
		Use: "deploy",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("  deployed to", env)
		},
	}

	db := &cobra.Command{
		Use: "db",
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			fmt.Println("  connecting to the", env, "database")
		},
	}
	db.AddCommand(&cobra.Command{
		Use: "reset",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("  dropped every table in", env)
		},
	})

	root.AddCommand(deploy, db)
	return root
}

func try(args ...string) {
	fmt.Println("ship", strings.Join(args, " "))
	cmd := newShip()
	cmd.SetArgs(args)
	cmd.SetErr(os.Stdout)
	cmd.SetErrPrefix("  Error:")
	cmd.Execute()
}

func main() {
	fmt.Println("--- Cobra as it comes")
	try("deploy", "--env", "prod")
	try("db", "reset", "--env", "prod")

	fmt.Println("\n--- with cobra.EnableTraverseRunHooks = true")
	cobra.EnableTraverseRunHooks = true
	try("deploy", "--env", "prod")
	try("db", "reset", "--env", "prod")
}
