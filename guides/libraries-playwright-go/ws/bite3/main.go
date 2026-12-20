package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mxschmitt/playwright-go"
)

// countProcs counts the running processes whose command line mentions "ms-playwright":
// the driver and the browser both live in folders with that name.
func countProcs() int {
	n := 0
	files, _ := filepath.Glob("/proc/[0-9]*/cmdline")
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err == nil && strings.Contains(string(b), "ms-playwright") {
			n++
		}
	}
	return n
}

func main() {
	pw, err := playwright.Run()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	browser, err := pw.Chromium.Launch()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	page, err := browser.NewPage()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if _, err := page.Goto("about:blank"); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println("playwright processes while running:", countProcs())
	fmt.Println("exiting without Close or Stop")
	os.Exit(0)
}
