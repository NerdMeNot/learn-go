package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/chromedp/chromedp"
)

func main() {
	log.SetFlags(0)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "<h1>Hello</h1>")
	}))
	defer srv.Close()

	// Start the browser with no timeout, then put the timeout on one step.
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	if err := chromedp.Do(ctx, chromedp.Navigate(srv.URL)); err != nil {
		log.Fatal(err)
	}
	stepCtx, stepCancel := context.WithTimeout(ctx, time.Second)
	_, err := chromedp.Run(stepCtx, chromedp.Text(chromedp.CSS("#nope")))
	stepCancel()
	fmt.Println("missing selector:", err)
	fmt.Println("  is DeadlineExceeded:", errors.Is(err, context.DeadlineExceeded))
	h1, err := chromedp.Run(ctx, chromedp.Text(chromedp.CSS("h1")))
	fmt.Printf("then, on the same browser: %q, %v\n", h1, err)

	// The same step, but the timeout is on the context that starts the browser.
	ctx2, cancel2 := chromedp.NewContext(context.Background())
	defer cancel2()
	firstCtx, firstCancel := context.WithTimeout(ctx2, time.Second)
	_, err = chromedp.Run(firstCtx, chromedp.Text(chromedp.CSS("#nope")))
	firstCancel()
	fmt.Println("missing selector, timeout on the first Run:", err)
	h1, err = chromedp.Run(ctx2, chromedp.Text(chromedp.CSS("h1")))
	fmt.Printf("then, on the same context: %q, %v\n", h1, err)
}
