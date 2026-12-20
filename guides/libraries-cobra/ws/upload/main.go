// One upload that fails, written three ways: with Run, with RunE, and with RunE
// plus SilenceUsage.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func upload() error {
	_, err := os.ReadFile("dist/app.tar.gz") // there is no dist/ folder
	if err != nil {
		return fmt.Errorf("upload: %w", err)
	}
	return nil
}

func main() {
	root := &cobra.Command{Use: "ship"}

	root.AddCommand(&cobra.Command{
		Use: "with-run",
		Run: func(cmd *cobra.Command, args []string) {
			if err := upload(); err != nil {
				fmt.Println("Error:", err)
				return
			}
		},
	})

	root.AddCommand(&cobra.Command{
		Use: "with-rune",
		RunE: func(cmd *cobra.Command, args []string) error {
			return upload()
		},
	})

	root.AddCommand(&cobra.Command{
		Use:          "with-rune-quiet",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return upload()
		},
	})

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
