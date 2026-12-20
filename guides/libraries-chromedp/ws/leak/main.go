package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"sync"

	"github.com/chromedp/chromedp"

	"example.com/chromedp-lab/internal/lab"
)

// leaky never calls the cancel func. Its context has no browser to share,
// so each call starts a browser of its own.
func leaky(allocCtx context.Context, url string) string {
	ctx, _ := chromedp.NewContext(allocCtx)
	if err := chromedp.Do(ctx, chromedp.Navigate(url)); err != nil {
		log.Fatal(err)
	}
	title, err := chromedp.Run(ctx, chromedp.Title())
	if err != nil {
		log.Fatal(err)
	}
	return title
}

// tabs starts one browser, then gives every URL a tab of its own.
func tabs(parent context.Context, urls []string) []string {
	titles := make([]string, len(urls))
	var wg sync.WaitGroup
	for i, url := range urls {
		wg.Go(func() {
			tabCtx, cancel := chromedp.NewContext(parent)
			defer cancel()
			if err := chromedp.Do(tabCtx, chromedp.Navigate(url)); err != nil {
				log.Fatal(err)
			}
			title, err := chromedp.Run(tabCtx, chromedp.Title())
			if err != nil {
				log.Fatal(err)
			}
			titles[i] = title
		})
	}
	wg.Wait()
	return titles
}

func main() {
	log.SetFlags(0)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "<title>Page %s</title>", r.URL.Path[1:])
	}))
	defer srv.Close()
	urls := []string{srv.URL + "/1", srv.URL + "/2", srv.URL + "/3"}

	// One browser, three tabs.
	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), chromedp.DefaultExecAllocatorOptions[:]...)
	ctx, ctxCancel := chromedp.NewContext(allocCtx)
	if err := chromedp.Do(ctx); err != nil { // starts the browser
		log.Fatal(err)
	}
	fmt.Println("tabs:", tabs(ctx, urls))
	fmt.Println("browsers running after the tabs are done:", lab.Browsers())
	ctxCancel()
	cancel()
	fmt.Println("browsers running after cancel:", lab.Browsers())

	// Three calls that forget the cancel func.
	allocCtx, cancel = chromedp.NewExecAllocator(context.Background(), chromedp.DefaultExecAllocatorOptions[:]...)
	for _, url := range urls {
		fmt.Println("leaky:", leaky(allocCtx, url))
	}
	fmt.Println("browsers running after three leaky calls:", lab.Browsers())
	cancel()
	fmt.Println("browsers running after the allocator is cancelled:", lab.Browsers())
}
