// ship: a small deploy tool with two subcommands and one flag they share.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	var env string

	root := &cobra.Command{Use: "ship", Short: "Deploy our services"}
	root.PersistentFlags().StringVarP(&env, "env", "e", "staging", "which environment")

	deploy := &cobra.Command{
		Use:   "deploy <service>",
		Short: "Deploy one service",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("deploying %s to %s\n", args[0], env)
			return nil
		},
	}

	status := &cobra.Command{
		Use:   "status",
		Short: "Show what's running",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("%s: api v41, worker v39\n", env)
			return nil
		},
	}

	root.AddCommand(deploy, status)
	if err := root.Execute(); err != nil {
		os.Exit(1) // Cobra has already printed the error
	}
}
