// k's two commands with urfave/cli v3: commands and flags as values.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:  "k",
		Usage: "A small kubectl",
		Commands: []*cli.Command{
			{
				Name:  "ls",
				Usage: "List the pods",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "output", Aliases: []string{"o"}, Value: "text", Usage: "output format: text or json"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Printf("ls: output=%s\n", cmd.String("output"))
					return nil
				},
			},
			{
				Name:      "logs",
				Usage:     "Print the logs of an app's pods",
				ArgsUsage: "<app>",
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "follow", Aliases: []string{"f"}, Usage: "keep following the logs"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.NArg() != 1 {
						return cli.Exit("usage: k logs [-f] <app>", 2)
					}
					fmt.Printf("logs: app=%s follow=%v\n", cmd.Args().First(), cmd.Bool("follow"))
					return nil
				},
			},
		},
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "k:", err)
		os.Exit(1)
	}
}
