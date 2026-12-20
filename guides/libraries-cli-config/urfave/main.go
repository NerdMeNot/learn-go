// tasks with urfave/cli v3: commands and flags described as values.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:  "tasks",
		Usage: "A small task list",
		Commands: []*cli.Command{
			{
				Name:      "add",
				Usage:     "Add a task",
				ArgsUsage: "<title>...",
				Flags: []cli.Flag{
					&cli.IntFlag{Name: "priority", Aliases: []string{"p"}, Value: 1, Usage: "priority, from 1 (low) to 3 (high)"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.NArg() == 0 {
						return cli.Exit("add: a title is required", 2)
					}
					fmt.Printf("added %q with priority %d\n", strings.Join(cmd.Args().Slice(), " "), cmd.Int("priority"))
					return nil
				},
			},
			{
				Name:  "list",
				Usage: "List tasks",
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "all", Usage: "include finished tasks"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("listing tasks, all:", cmd.Bool("all"))
					return nil
				},
			},
		},
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "tasks:", err)
		os.Exit(1)
	}
}
