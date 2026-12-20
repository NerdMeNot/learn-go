// The quick example: a req client talking to a small API run by httptest in this
// same program. One GET with the answer decoded for us, then a POST with the
// whole conversation printed.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/imroc/req/v3"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Order struct {
	Item string `json:"item"`
	Qty  int    `json:"qty"`
}

type Receipt struct {
	Number int    `json:"number"`
	Item   string `json:"item"`
}

func api() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header()["Date"] = nil // leave the Date header out so the output is the same every run
		json.NewEncoder(w).Encode(User{ID: 1, Name: "Ada Lovelace"})
	})
	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		var o Order
		json.NewDecoder(r.Body).Decode(&o)
		w.Header()["Date"] = nil
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(Receipt{Number: 1001, Item: o.Item})
	})
	return mux
}

// tidy makes a dump easier to read here: Windows-style line endings become plain
// ones, and the test server's random port becomes PORT.
func tidy(dump, addr string) string {
	dump = strings.ReplaceAll(dump, "\r\n", "\n")
	return strings.ReplaceAll(dump, addr, "127.0.0.1:PORT")
}

func main() {
	srv := httptest.NewServer(api())
	defer srv.Close()

	client := req.C().
		SetBaseURL(srv.URL).
		SetTimeout(5 * time.Second)

	var user User
	resp, err := client.R().
		SetPathParam("id", "1").
		SetSuccessResult(&user).
		Get("/users/{id}")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resp.Status, "->", user.Name)

	var receipt Receipt
	resp, err = client.R().
		SetBody(&Order{Item: "teapot", Qty: 2}).
		SetSuccessResult(&receipt).
		EnableDump().
		Post("/orders")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resp.Status, "-> order", receipt.Number, "for", receipt.Item)
	fmt.Println()
	fmt.Print(tidy(resp.Dump(), srv.Listener.Addr().String()))
}
