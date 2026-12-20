// A tool whose real output goes to stdout. The bar is built two ways, picked
// by the first argument, so we can see where its frames end up.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/schollz/progressbar/v3"
)

func main() {
	var bar *progressbar.ProgressBar
	if os.Args[1] == "new" {
		bar = progressbar.New(3)
	} else {
		bar = progressbar.Default(3)
	}
	for i := 1; i <= 3; i++ {
		time.Sleep(100 * time.Millisecond)
		bar.Add(1)
	}
	fmt.Println("sum: 42")
}
