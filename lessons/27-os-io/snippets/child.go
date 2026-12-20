package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// sum is a small command-line tool: it adds the numbers on standard input,
// one per line, and exits with status 1 on a line that is not a number.
func sum() {
	defer fmt.Println("deferred: done")
	fmt.Println("args:", os.Args[1:])
	total := 0
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		n, err := strconv.Atoi(strings.TrimSpace(sc.Text()))
		if err != nil {
			fmt.Fprintln(os.Stderr, "sum:", err)
			os.Exit(1) // ends the program here: deferred calls do not run
		}
		total += n
	}
	fmt.Println("total:", total)
}

func main() {
	if os.Getenv("RUN_SUM") == "1" {
		sum()
		return
	}
	// The program runs itself as a child process, the way a shell would run
	// `sum -v < input`, so the page can show stdin, arguments and exit codes.
	for _, input := range []string{"1\n2\n3\n", "1\ntwo\n3\n"} {
		cmd := exec.Command(os.Args[0], "-v")
		cmd.Env = append(os.Environ(), "RUN_SUM=1")
		cmd.Stdin = strings.NewReader(input)
		out, err := cmd.CombinedOutput()
		fmt.Printf("$ printf %q | sum -v\n%s", input, out)
		code := 0
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		}
		fmt.Println("exit status:", code)
	}
}
