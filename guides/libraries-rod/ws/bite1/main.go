// Element waits for the page to catch up. Elements, and Has, do not.
package main

import (
	"fmt"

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

	page := browser.MustPage(srv.URL) // returns once the page has loaded; the script is still waiting

	has, _, err := page.Has(".item")
	fmt.Println("Has:      ", has, err)
	fmt.Println("Elements: ", len(page.MustElements(".item")), "products")

	page.MustElement(".item") // this one retries until a product shows up
	fmt.Println("Element waited, then Elements finds", len(page.MustElements(".item")), "products")
}
