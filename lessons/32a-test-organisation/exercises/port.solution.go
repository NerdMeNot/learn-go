package conf

import (
	"fmt"
	"os"
	"strconv"
)

// Port reads the port to listen on from $PORT. Unset or empty means 8080. Anything that is
// not a whole number from 1 to 65535 is an error that names the bad value.
func Port() (int, error) {
	s := os.Getenv("PORT")
	if s == "" {
		return 8080, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 65535 {
		return 0, fmt.Errorf("PORT=%q: want a number from 1 to 65535", s)
	}
	return n, nil
}
