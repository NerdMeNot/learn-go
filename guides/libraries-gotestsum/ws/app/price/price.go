// Package price turns cents into text.
package price

import "fmt"

// Format writes 1250 as "$12.50".
func Format(cents int) string {
	return fmt.Sprintf("$%d.%02d", cents/100, cents%100)
}
