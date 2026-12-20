package main

import (
	"context"
	"fmt"
	"os"
)

func main() {
	comment := `Great post! <img src=x onerror="alert(document.cookie)">`
	fmt.Println("with { comment }:")
	_ = escaped(comment).Render(context.Background(), os.Stdout)
	fmt.Println()
	fmt.Println("with templ.Raw(comment):")
	_ = trusted(comment).Render(context.Background(), os.Stdout)
	fmt.Println()
}
