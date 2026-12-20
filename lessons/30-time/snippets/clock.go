package main

import (
	"fmt"
	"time"
)

func main() {
	opens := time.Date(2026, time.November, 28, 9, 15, 0, 0, time.UTC)
	closes := time.Date(2026, time.November, 28, 15, 30, 0, 0, time.UTC)

	fmt.Println("opens: ", opens.Format("2006-01-02 03:04"))
	fmt.Println("closes:", closes.Format("2006-01-02 03:04"))
}
