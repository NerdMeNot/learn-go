package main

import (
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
)

// exportUsers writes the users as CSV. It has no idea where to.
func exportUsers(w io.Writer) {
	fmt.Fprintln(w, "id,email,phone")
	fmt.Fprintln(w, "1,ada@example.com,555-0142")
}

func main() {
	fmt.Println("--- to the terminal")
	exportUsers(os.Stdout)

	fmt.Println("--- to a gzipped file, and read back out of it")
	f, _ := os.Create("users.csv.gz")
	zw := gzip.NewWriter(f)
	exportUsers(zw)
	zw.Close()
	f.Close()
	f, _ = os.Open("users.csv.gz")
	zr, _ := gzip.NewReader(f)
	io.Copy(os.Stdout, zr)

	fmt.Println("--- to whoever asked over HTTP")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		exportUsers(w)
	}))
	defer srv.Close()
	res, _ := http.Get(srv.URL)
	io.Copy(os.Stdout, res.Body)
	res.Body.Close()
}
