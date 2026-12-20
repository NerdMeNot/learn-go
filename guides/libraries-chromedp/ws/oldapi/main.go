//go:build oldapi

package main

import (
	"context"
	"fmt"
	"log"

	"github.com/chromedp/chromedp"
)

func main() {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	var title, price string
	err := chromedp.Run(ctx,
		chromedp.Navigate("https://example.com/shop"),
		chromedp.Title(&title),
		chromedp.Text("#price", &price, chromedp.ByID),
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(title, price)
}
