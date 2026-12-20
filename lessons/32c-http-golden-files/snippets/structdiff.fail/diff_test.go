package orders

import (
	"fmt"
	"strings"
)

// lineDiff compares two texts line by line: "-" lines are only in want, "+" lines only
// in got. It pairs lines by position, which is enough when lines change in place or are
// added at the end; a real diff (diff -u, or go-cmp's cmp.Diff) also finds moved lines.
func lineDiff(want, got string) string {
	w := strings.Split(strings.TrimSuffix(want, "\n"), "\n")
	g := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	var b strings.Builder
	for i := range max(len(w), len(g)) {
		wl, gl := line(w, i), line(g, i)
		if wl == gl {
			fmt.Fprintf(&b, "  %s\n", wl)
			continue
		}
		if i < len(w) {
			fmt.Fprintf(&b, "- %s\n", wl)
		}
		if i < len(g) {
			fmt.Fprintf(&b, "+ %s\n", gl)
		}
	}
	return b.String()
}

func line(lines []string, i int) string {
	if i < len(lines) {
		return lines[i]
	}
	return ""
}
