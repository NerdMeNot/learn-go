// tasks with only the standard library: one flag.FlagSet per subcommand.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func usage() {
	fmt.Fprintln(os.Stderr, `tasks: a small task list

Usage:
  tasks add [-priority n] <title>...
  tasks list [-all]

Run "tasks <command> -h" for a command's flags.`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch cmd, args := os.Args[1], os.Args[2:]; cmd {
	case "add":
		fs := flag.NewFlagSet("add", flag.ExitOnError)
		priority := fs.Int("priority", 1, "priority, from 1 (low) to 3 (high)")
		fs.Parse(args)
		if fs.NArg() == 0 {
			fmt.Fprintln(os.Stderr, "add: a title is required")
			os.Exit(2)
		}
		fmt.Printf("added %q with priority %d\n", strings.Join(fs.Args(), " "), *priority)
	case "list":
		fs := flag.NewFlagSet("list", flag.ExitOnError)
		all := fs.Bool("all", false, "include finished tasks")
		fs.Parse(args)
		fmt.Println("listing tasks, all:", *all)
	case "-h", "-help", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "tasks: unknown command %q\n", cmd)
		usage()
		os.Exit(2)
	}
}
