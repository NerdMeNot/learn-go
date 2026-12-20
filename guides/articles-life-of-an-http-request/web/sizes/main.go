package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func talk(w http.ResponseWriter, r *http.Request) {
	n, _ := strconv.Atoi(r.URL.Query().Get("bytes"))
	w.Write([]byte(strings.Repeat("a", n))) // say n bytes, in one go
	time.Sleep(5 * time.Second)             // then take the usual nap
}

func main() {
	http.HandleFunc("/", talk)
	fmt.Println("listening on :8080")
	http.ListenAndServe(":8080", nil)
}
