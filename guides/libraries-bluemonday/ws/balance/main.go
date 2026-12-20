package main

import (
	"fmt"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// balance parses a fragment the way a browser would and writes it back out
// with every tag closed.
func balance(fragment string) string {
	body := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := html.ParseFragment(strings.NewReader(fragment), body)
	if err != nil {
		return err.Error()
	}
	var sb strings.Builder
	for _, n := range nodes {
		if err := html.Render(&sb, n); err != nil {
			return err.Error()
		}
	}
	return sb.String()
}

// ancestors lists the elements around the first text node containing want.
func ancestors(n *html.Node, want string, path []string) []string {
	if n.Type == html.TextNode && strings.Contains(n.Data, want) {
		return path
	}
	if n.Type == html.ElementNode {
		path = append(path, n.Data)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if found := ancestors(c, want, path); found != nil {
			return found
		}
	}
	return nil
}

func check(label, comment string) {
	page := `<div class="comment">` + comment + `</div><footer>Contact us</footer>`
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(label)
	fmt.Println("  comment: ", comment)
	fmt.Println("  \"Contact us\" sits inside:", strings.Join(ancestors(doc, "Contact us", nil), " > "))
	fmt.Println()
}

func main() {
	policy := bluemonday.UGCPolicy()
	typed := `Thanks, <b>that fixed it`

	check("sanitised only:", policy.Sanitize(typed))
	check("balanced, then sanitised:", policy.Sanitize(balance(typed)))
}
