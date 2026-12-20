package size

import (
	"strconv"
	"strings"
)

// Parse reads "10KB" or "3MB" as bytes. Bug: it forgets lowercase units.
func Parse(s string) (int, error) {
	mult := 1
	switch {
	case strings.HasSuffix(s, "KB"):
		mult, s = 1024, strings.TrimSuffix(s, "KB")
	case strings.HasSuffix(s, "MB"):
		mult, s = 1024*1024, strings.TrimSuffix(s, "MB")
	}
	n, err := strconv.Atoi(s)
	return n * mult, err
}
