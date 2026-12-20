// The greeter with only the standard library: JSON over HTTP, one route per call,
// and a stream as newline-delimited JSON that the server flushes line by line.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
)

type GreetRequest struct {
	Name string `json:"name"`
}

type GreetResponse struct {
	Greeting string `json:"greeting"`
}

func greet(w http.ResponseWriter, r *http.Request) {
	var req GreetRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, `{"error":"bad json"}`, http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		http.Error(w, `{"error":"name is required"}`, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(GreetResponse{Greeting: "Hello, " + req.Name})
}

func countdown(w http.ResponseWriter, r *http.Request) {
	from, err := strconv.Atoi(r.URL.Query().Get("from"))
	if err != nil {
		http.Error(w, "from must be a number", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/x-ndjson")
	enc := json.NewEncoder(w)
	for n := from; n > 0; n-- {
		enc.Encode(map[string]int{"n": n})
		http.NewResponseController(w).Flush() // send this line now, not at the end
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /greet", greet)
	mux.HandleFunc("GET /countdown", countdown)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	for _, body := range []string{`{"name":"Ada"}`, `{"name":""}`} {
		resp, err := http.Post(srv.URL+"/greet", "application/json", bytes.NewBufferString(body))
		if err != nil {
			panic(err)
		}
		var out bytes.Buffer
		out.ReadFrom(resp.Body)
		resp.Body.Close()
		fmt.Printf("POST /greet %s -> %d %s", body, resp.StatusCode, out.String())
	}

	resp, err := http.Get(srv.URL + "/countdown?from=3")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		fmt.Println("stream:", sc.Text())
	}
}
