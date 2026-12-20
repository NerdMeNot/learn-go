package main

import (
	"context"
	"log"
	"os"
)

func main() {
	books := []Book{
		{Title: "Go & the <Art> of Compilers", Stock: 3},
		{Title: "Sold Out Sequel", Stock: 0},
	}
	err := page("Ann <b>", "javascript:alert(1)", books).Render(context.Background(), os.Stdout)
	if err != nil {
		log.Fatal(err)
	}
}
