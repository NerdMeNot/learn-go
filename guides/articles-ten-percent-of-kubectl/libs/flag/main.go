// k's two commands, `ls [-o text|json]` and `logs [-f] <app>`, with the standard library.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: k <ls|logs> ...")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "ls":
		fs := flag.NewFlagSet("ls", flag.ExitOnError)
		output := fs.String("o", "text", "output format: text or json")
		fs.Parse(os.Args[2:])
		fmt.Printf("ls: output=%s\n", *output)
	case "logs":
		fs := flag.NewFlagSet("logs", flag.ExitOnError)
		follow := fs.Bool("f", false, "keep following the logs")
		fs.Parse(os.Args[2:])
		if fs.NArg() != 1 {
			fmt.Fprintln(os.Stderr, "usage: k logs [-f] <app>")
			os.Exit(2)
		}
		fmt.Printf("logs: app=%s follow=%v\n", fs.Arg(0), *follow)
	default:
		fmt.Fprintf(os.Stderr, "k: unknown command %q\n", os.Args[1])
		os.Exit(2)
	}
}
