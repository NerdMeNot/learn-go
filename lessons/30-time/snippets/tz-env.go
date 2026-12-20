package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	// Local is set up from TZ the first time it is used, so set TZ before any use.
	os.Setenv("TZ", "Asia/Tokyo")
	t := time.Date(2026, time.November, 28, 15, 30, 0, 0, time.UTC)
	fmt.Println("Local:", t.Local())

	os.Setenv("TZ", "America/New_York") // too late: Local has been read already
	fmt.Println("Local:", t.Local())
}
