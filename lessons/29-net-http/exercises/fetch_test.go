package fetch

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type item struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func server() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ok", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"id": 7, "name": "mug"}`)
	})
	mux.HandleFunc("GET /broken", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error": "database down"}`, http.StatusInternalServerError)
	})
	mux.HandleFunc("GET /garbage", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"id": 7,`)
	})
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done() // never answers while the client waits
	})
	return httptest.NewServer(mux)
}

func TestJSON(t *testing.T) {
	srv := server()
	defer srv.Close()
	var it item
	if err := JSON(context.Background(), srv.Client(), srv.URL+"/ok", &it); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if it != (item{ID: 7, Name: "mug"}) {
		t.Errorf("got %+v", it)
	}
}

func TestJSONErrors(t *testing.T) {
	srv := server()
	defer srv.Close()
	for _, path := range []string{"/broken", "/garbage", "/missing"} {
		it := item{Name: "untouched"}
		err := JSON(context.Background(), srv.Client(), srv.URL+path, &it)
		if err == nil {
			t.Errorf("%s: no error", path)
		}
		if path != "/garbage" && it.Name != "untouched" {
			t.Errorf("%s: v was changed to %+v on an error status", path, it)
		}
	}
}

func TestJSONTimeout(t *testing.T) {
	srv := server()
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	var it item
	err := JSON(ctx, srv.Client(), srv.URL+"/slow", &it)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want one that wraps context.DeadlineExceeded", err)
	}
}
