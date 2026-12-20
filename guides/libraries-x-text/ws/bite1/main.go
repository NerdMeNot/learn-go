// A cases.Caser is not safe to share between goroutines.
package main

import (
	"fmt"
	"os"
	"sync"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func main() {
	shared := cases.Title(language.English)
	own := len(os.Args) > 1 && os.Args[1] == "own"

	var wg sync.WaitGroup
	wrong := make([]string, 8) // the first wrong answer each goroutine saw
	for i := range wrong {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := shared
			if own {
				c = cases.Title(language.English)
			}
			for range 200000 {
				if got := c.String("hello world"); got != "Hello World" {
					wrong[i] = got
					return
				}
			}
		}()
	}
	wg.Wait()

	failed := 0
	for i, got := range wrong {
		if got != "" {
			failed++
			fmt.Printf("goroutine %d got %q\n", i, got)
		}
	}
	fmt.Printf("%d of 8 goroutines saw a wrong answer\n", failed)
	if failed > 0 {
		os.Exit(1)
	}
}
