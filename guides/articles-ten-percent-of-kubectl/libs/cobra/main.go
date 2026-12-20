// k's two commands with Cobra.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{Use: "k", Short: "A small kubectl"}

	var output string
	ls := &cobra.Command{
		Use:   "ls",
		Short: "List the pods",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("ls: output=%s\n", output)
		},
	}
	ls.Flags().StringVarP(&output, "output", "o", "text", "output format: text or json")

	var follow bool
	logs := &cobra.Command{
		Use:   "logs <app>",
		Short: "Print the logs of an app's pods",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("logs: app=%s follow=%v\n", args[0], follow)
		},
	}
	logs.Flags().BoolVarP(&follow, "follow", "f", false, "keep following the logs")

	root.AddCommand(ls, logs)
	if err := root.Execute(); err != nil {
		os.Exit(1) // Cobra has already printed the error and the usage
	}
}
