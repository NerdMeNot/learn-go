// Printing a line while a bar is on screen: fmt.Println against progressbar.Bprintln.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/schollz/progressbar/v3"
)

func main() {
	names := []string{"a.txt", "b.txt", "c.txt"}
	bar := progressbar.Default(int64(len(names)), "checking")
	for _, name := range names {
		time.Sleep(100 * time.Millisecond)
		if os.Args[1] == "bprintln" {
			progressbar.Bprintln(bar, "checked", name)
		} else {
			fmt.Println("checked", name)
		}
		bar.Add(1)
	}
}
