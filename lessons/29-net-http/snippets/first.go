package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

func tasks(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "buy milk")
	fmt.Fprintln(w, "call Ana")
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(tasks)) // start serving
	defer srv.Close()

	resp, err := http.Get(srv.URL) // now ask, like a browser would
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println(resp.Status)
	fmt.Print(string(body))
}
