// What a failed lookup looks like, and what Timeout really measures.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"example.com/rod/site"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

func main() {
	srv := site.New()
	defer srv.Close()

	path, _ := launcher.LookPath()
	browser := rod.New().ControlURL(launcher.New().Bin(path).MustLaunch()).MustConnect()
	defer browser.MustClose()

	page := browser.MustPage(srv.URL)

	// The Must methods panic. rod.Try turns the panic back into an error.
	err := rod.Try(func() { page.Timeout(time.Second).MustElement("#checkout") })
	var panicked *rod.TryError
	if errors.As(err, &panicked) {
		fmt.Println("MustElement panicked with:   ", panicked.Value)
	}

	_, err = page.Timeout(time.Second).Element("#checkout")
	fmt.Println("Element, no such element:    ", err, "| deadline exceeded:", errors.Is(err, context.DeadlineExceeded))

	// "Two seconds ought to be plenty", set once, near the top.
	limited := page.Timeout(2 * time.Second)
	for i := 1; i <= 4; i++ {
		time.Sleep(600 * time.Millisecond) // your own slow work: saving, parsing, waiting your turn
		_, err := limited.Element(".item")
		fmt.Printf("lookup %d at %.1fs: %v\n", i, 0.6*float64(i), err)
	}
}
