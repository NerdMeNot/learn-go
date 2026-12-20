package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html/charset"
)

func main() {
	// A page in ISO-8859-1: the single byte \xe9 is é.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=iso-8859-1")
		fmt.Fprint(w, "<html><body><h1>Caf\xe9 cr\xe8me</h1></body></html>")
	}))
	defer srv.Close()

	// 1. Straight from the body.
	resp, err := http.Get(srv.URL)
	if err != nil {
		log.Fatal(err)
	}
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	resp.Body.Close()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("as is:     %q\n", doc.Find("h1").Text())

	// 2. Converted to UTF-8 first, using the Content-Type header.
	resp, err = http.Get(srv.URL)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	utf8, err := charset.NewReader(resp.Body, resp.Header.Get("Content-Type"))
	if err != nil {
		log.Fatal(err)
	}
	doc, err = goquery.NewDocumentFromReader(utf8)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("converted: %q\n", doc.Find("h1").Text())
}
