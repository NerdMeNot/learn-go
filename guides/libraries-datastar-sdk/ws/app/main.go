package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"time"

	"github.com/starfederation/datastar-go/datastar"
)

type Signals struct {
	Count int `json:"count"`
}

// count reads the page's signals, then answers with one new element and one new signal.
func count(w http.ResponseWriter, r *http.Request) {
	var s Signals
	if err := datastar.ReadSignals(r, &s); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	sse := datastar.NewSSE(w, r)
	sse.PatchElements(fmt.Sprintf(`<div id="count">%d</div>`, s.Count+1))
	sse.MarshalAndPatchSignals(Signals{Count: s.Count + 1})
}

// deploy pushes progress for as long as the page is still there.
func deploy(w http.ResponseWriter, r *http.Request) {
	sse := datastar.NewSSE(w, r)
	for _, step := range []string{"checkout", "build", "deploy"} {
		if sse.IsClosed() {
			return
		}
		sse.PatchElements(
			fmt.Sprintf(`<li>%s: done</li>`, step),
			datastar.WithSelector("#log"),
			datastar.WithMode(datastar.ElementPatchModeAppend),
		)
		time.Sleep(50 * time.Millisecond)
	}
}

func get(url string) {
	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Println(resp.Status, resp.Header.Get("Content-Type"))
	fmt.Println(string(body))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/count", count)
	mux.HandleFunc("/deploy", deploy)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// A Go client stands in for the browser. Datastar's JavaScript sends the page's
	// signals in a ?datastar= query parameter on a GET.
	signals := url.QueryEscape(`{"count":41}`)
	fmt.Println("--- GET /count with count=41")
	get(srv.URL + "/count?datastar=" + signals)

	fmt.Println("--- GET /count with no signals at all")
	get(srv.URL + "/count")

	fmt.Println("--- GET /deploy")
	get(srv.URL + "/deploy")
}
