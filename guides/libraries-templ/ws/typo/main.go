package main

import (
	"context"
	"os"
)

type Book struct {
	Title string
	Stock int
}

func main() {
	_ = row(Book{Title: "Sold Out Sequel"}).Render(context.Background(), os.Stdout)
}
