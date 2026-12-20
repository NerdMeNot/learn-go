package main

import (
	"context"
	"fmt"
	"os"
)

func main() {
	urls := []string{
		"https://example.com/a?b=1",
		"/relative/path",
		"mailto:ann@example.com",
		"sms:+15550100",
		"myapp://open/42",
	}
	_ = links(urls).Render(context.Background(), os.Stdout)
	fmt.Println()
	fmt.Println("with templ.SafeURL:")
	_ = trustedLink("myapp://open/42").Render(context.Background(), os.Stdout)
	fmt.Println()
}
