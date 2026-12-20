package main

import (
	"bufio"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"
)

func main() {
	// The same three updates as the WebSocket version, with nothing but net/http.
	events := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		rc := http.NewResponseController(w)
		for _, line := range []string{"checkout 25%", "build 60%", "deploy 100%"} {
			fmt.Fprintf(w, "data: %s\n\n", line)
			rc.Flush()
			time.Sleep(50 * time.Millisecond)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(events))
	defer srv.Close()

	// A Go client stands in for the browser's EventSource.
	resp, err := http.Get(srv.URL)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	fmt.Println("content type:", resp.Header.Get("Content-Type"))

	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		if data, ok := strings.CutPrefix(sc.Text(), "data: "); ok {
			fmt.Println("page:", data)
		}
	}
}
