package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
)

type Task struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func fetch(url string) {
	resp, err := http.Get(url)
	if err != nil { // 1. did we get any answer?
		fmt.Println(err)
		return
	}
	defer resp.Body.Close() // 2. close it when we're done

	if resp.StatusCode != http.StatusOK { // 3. was the answer "yes"?
		fmt.Println("server said:", resp.Status)
		return
	}
	var t Task
	err = json.NewDecoder(resp.Body).Decode(&t) // 4. read it
	fmt.Printf("%+v %v\n", t, err)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks/1", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"title": "buy milk", "done": true}`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	fetch(srv.URL + "/tasks/1")
	fetch(srv.URL + "/tasks/2")
}
