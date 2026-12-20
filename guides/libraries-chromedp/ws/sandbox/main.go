package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/chromedp/chromedp"

	"example.com/chromedp-lab/internal/lab"
)

func main() {
	log.SetFlags(0)
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	if err := chromedp.Do(ctx); err != nil { // starts the browser and opens a tab
		log.Fatal(err)
	}
	fmt.Println("this program runs as user", os.Getuid())
	for _, flag := range lab.Flags("--headless", "--no-sandbox", "--remote-debugging") {
		fmt.Println("Chrome was started with", flag)
	}
}
