// k's two commands with Kong: the command line is a struct.
package main

import (
	"fmt"

	"github.com/alecthomas/kong"
)

type Ls struct {
	Output string `short:"o" default:"text" enum:"text,json" help:"Output format."`
}

func (c *Ls) Run() error {
	fmt.Printf("ls: output=%s\n", c.Output)
	return nil
}

type Logs struct {
	Follow bool   `short:"f" help:"Keep following the logs."`
	App    string `arg:"" help:"The app whose pods to read."`
}

func (c *Logs) Run() error {
	fmt.Printf("logs: app=%s follow=%v\n", c.App, c.Follow)
	return nil
}

var cli struct {
	Ls   Ls   `cmd:"" help:"List the pods."`
	Logs Logs `cmd:"" help:"Print the logs of an app's pods."`
}

func main() {
	ctx := kong.Parse(&cli, kong.Name("k"), kong.Description("A small kubectl."))
	ctx.FatalIfErrorf(ctx.Run())
}
