package main

import (
	"fmt"
	"log"
	"os"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/components"
	. "maragu.dev/gomponents/html"
)

func navLink(href, name, current string) Node {
	return A(Href(href), Classes{"active": href == current}, Text(name))
}

func nav(loggedIn bool, current string) Node {
	return Nav(
		navLink("/", "Home", current),
		navLink("/about", "About", current),
		If(loggedIn, navLink("/profile", "Profile", current)),
	)
}

func greeting(name string, posts []string) Node {
	return Div(
		P(Textf("Hello, %s!", name)),
		Ul(Map(posts, func(p string) Node {
			return Li(Text(p))
		})),
		ID("main"),
	)
}

func main() {
	posts := []string{"First post", "Tom & Jerry <3"}

	fmt.Println(nav(true, "/about"))
	fmt.Println(nav(false, "/"))
	fmt.Println(greeting(`<script>alert("hi")</script>`, posts))
	fmt.Println()

	page := HTML5(HTML5Props{
		Title:    "Pages",
		Language: "en",
		Body:     []Node{H1(Text("Hello"))},
	})
	if err := page.Render(os.Stdout); err != nil {
		log.Fatal(err)
	}
	fmt.Println()
}
