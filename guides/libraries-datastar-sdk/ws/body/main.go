package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/starfederation/datastar-go/datastar"
)

type Signals struct {
	Name string `json:"name"`
}

// wrongOrder opens the stream first, then reads the signals.
func wrongOrder(w http.ResponseWriter, r *http.Request) {
	sse := datastar.NewSSE(w, r)
	var s Signals
	if err := datastar.ReadSignals(r, &s); err != nil {
		sse.PatchElements(`<p id="error">` + err.Error() + `</p>`)
		return
	}
	sse.PatchElements(`<p id="hello">Hello, ` + s.Name + `</p>`)
}

// rightOrder reads the signals, then opens the stream.
func rightOrder(w http.ResponseWriter, r *http.Request) {
	var s Signals
	if err := datastar.ReadSignals(r, &s); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	sse := datastar.NewSSE(w, r)
	sse.PatchElements(`<p id="hello">Hello, ` + s.Name + `</p>`)
}

// fullDuplex asks net/http to leave the request body readable while the response is written.
func fullDuplex(w http.ResponseWriter, r *http.Request) {
	if err := http.NewResponseController(w).EnableFullDuplex(); err != nil {
		panic(err)
	}
	wrongOrder(w, r)
}

func post(name string, h http.HandlerFunc, http2 bool) {
	srv := httptest.NewUnstartedServer(h)
	client := http.DefaultClient
	if http2 {
		srv.EnableHTTP2 = true
		srv.StartTLS()
		client = srv.Client()
	} else {
		srv.Start()
	}
	defer srv.Close()
	resp, err := client.Post(srv.URL, "application/json", strings.NewReader(`{"name":"Ada"}`))
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Println("---", name, "("+resp.Proto+")")
	fmt.Print(string(body))
}

func main() {
	post("NewSSE, then ReadSignals", wrongOrder, false)
	post("ReadSignals, then NewSSE", rightOrder, false)
	post("NewSSE, then ReadSignals, EnableFullDuplex", fullDuplex, false)
	post("NewSSE, then ReadSignals, over HTTP/2", wrongOrder, true)
}
