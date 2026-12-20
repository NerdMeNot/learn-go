package size

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseSize reads a size such as "512B", "10KB" or "3MB" (1KB = 1024 bytes) and
// returns it in bytes. A missing or unknown unit, or a number that is not a whole
// non-negative number, is an error.
func ParseSize(s string) (int64, error) {
	units := []struct {
		suffix string
		mult   int64
	}{{"KB", 1 << 10}, {"MB", 1 << 20}, {"B", 1}}
	for _, u := range units {
		num, ok := strings.CutSuffix(s, u.suffix)
		if !ok {
			continue
		}
		n, err := strconv.ParseInt(num, 10, 64)
		if err != nil || n < 0 {
			return 0, fmt.Errorf("size %q: not a whole number of %s", s, u.suffix)
		}
		return n * u.mult, nil
	}
	return 0, fmt.Errorf("size %q: no unit (B, KB or MB)", s)
}
