// Package lab looks at the Chrome browsers that are running, by reading /proc.
package lab

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
)

// browserArgs returns the command line of each running Chrome browser process, not
// of the helper processes each one starts. chromedp starts a browser with
// --remote-debugging-pipe, and a helper process has a --type= flag.
func browserArgs() [][]string {
	files, _ := filepath.Glob("/proc/[0-9]*/cmdline")
	var all [][]string
	for _, f := range files {
		cmdline, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		if bytes.Contains(cmdline, []byte("--remote-debugging-pipe")) && !bytes.Contains(cmdline, []byte("--type=")) {
			all = append(all, strings.Split(strings.TrimRight(string(cmdline), "\x00"), "\x00"))
		}
	}
	return all
}

// Browsers counts the Chrome browsers that are running.
func Browsers() int {
	return len(browserArgs())
}

// Flags returns the command line flags of the first running Chrome browser that
// start with one of the prefixes.
func Flags(prefixes ...string) []string {
	all := browserArgs()
	if len(all) == 0 {
		return nil
	}
	var found []string
	for _, arg := range all[0] {
		for _, p := range prefixes {
			if strings.HasPrefix(arg, p) {
				found = append(found, arg)
			}
		}
	}
	return found
}
