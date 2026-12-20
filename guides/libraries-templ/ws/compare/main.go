package main

import (
	"fmt"
	"html/template"
	"os"
)

type Book struct {
	Title string
	Stock int
}

func main() {
	t := template.Must(template.New("shelf").Parse(`<li>{{.Titel}} ({{.Stock}} left)</li>`))
	fmt.Println("parsed fine")
	err := t.Execute(os.Stdout, Book{Title: "Sold Out Sequel", Stock: 0})
	fmt.Println()
	fmt.Println("error:", err)
}
