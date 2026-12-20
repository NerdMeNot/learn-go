package size

import "fmt"

const (
	_  = iota
	KB = 1 << (10 * iota)
	MB
	GB
)

// Human formats a number of bytes for people: below 1 KB it prints the bytes ("512 B");
// otherwise the largest unit that fits, with one decimal ("1.5 KB", "2.0 GB").
func Human(n int64) string {
	if n >= GB {
		return fmt.Sprintf("%.1f GB", float64(n)/GB)
	}
	if n >= MB {
		return fmt.Sprintf("%.1f MB", float64(n)/MB)
	}
	if n >= KB {
		return fmt.Sprintf("%.1f KB", float64(n)/KB)
	}
	return fmt.Sprintf("%d B", n)
}
