// Mistake: using the result before checking the error.
package main

import (
	"fmt"
	"os"
)

func main() {
	info, err := os.Stat("report.csv")
	fmt.Println("size:", info.Size())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
}
