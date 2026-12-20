package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	// flag.Parse() reads the real command line. A FlagSet reads a slice
	// we hand it, so we can try it with words of our choosing.
	fs := flag.NewFlagSet("todo", flag.ContinueOnError)
	fs.SetOutput(os.Stdout)
	file := fs.String("file", "todo.txt", "where the list lives")
	top := fs.Int("top", 10, "how many tasks to show")
	all := fs.Bool("all", false, "include finished tasks")

	err := fs.Parse([]string{"-file", "work.txt", "--top=3", "-all", "bike"})
	fmt.Println(*file, *top, *all, fs.Args(), err)

	err = fs.Parse([]string{"-top", "three"})
	fmt.Println("error:", err)
}
