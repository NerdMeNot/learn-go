// A 404 and a 503 are not errors to req: err is nil, and the result is left empty.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/imroc/req/v3"
)

type User struct {
	Name string `json:"name"`
}

func api() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		switch r.PathValue("id") {
		case "1":
			json.NewEncoder(w).Encode(User{Name: "Ada"})
		case "2":
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"message":"no such user"}`)
		default:
			http.Error(w, "overloaded", http.StatusServiceUnavailable)
		}
	})
	return mux
}

func main() {
	srv := httptest.NewServer(api())
	defer srv.Close()

	client := req.C().SetBaseURL(srv.URL)

	fmt.Println("checking only err:")
	for _, id := range []string{"1", "2", "3"} {
		var u User
		resp, err := client.R().SetPathParam("id", id).SetSuccessResult(&u).Get("/users/{id}")
		if err != nil {
			fmt.Println("  error:", err)
			continue
		}
		fmt.Printf("  user %s: %s, hello %q\n", id, resp.Status, u.Name)
	}

	fmt.Println("checking IsSuccessState:")
	for _, id := range []string{"1", "2", "3"} {
		var u User
		resp, err := client.R().SetPathParam("id", id).SetSuccessResult(&u).Get("/users/{id}")
		if err != nil {
			fmt.Println("  error:", err)
			continue
		}
		if !resp.IsSuccessState() {
			fmt.Printf("  user %s: not OK (%s) %s\n", id, resp.Status, resp.String())
			continue
		}
		fmt.Printf("  user %s: %s, hello %q\n", id, resp.Status, u.Name)
	}
}
