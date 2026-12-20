package shop

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

var queries = []string{
	"q=lamp&sort=price",
	"category=garden&max_price=40&sort=rating",
	"q=steel&min_rating=4&sort=price",
	"category=kitchen&sort=name&limit=50",
	"q=oak",
	"max_price=15&sort=rating",
	"category=tools&q=set&sort=price",
	"min_rating=4.5&sort=rating&limit=10",
}

func newTestServer() http.Handler {
	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelInfo}))
	return NewServer(NewStore(5000), log)
}

func serve(h http.Handler, query string) []byte {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/search?"+query, nil))
	if w.Code != http.StatusOK {
		panic(w.Code)
	}
	return w.Body.Bytes()
}

var update = flag.Bool("update", false, "rewrite testdata/answers.txt")

// TestSameAnswers checks every query's response, byte for byte, against the
// SHA-256 sums the first version of the server gave. A faster server that
// answers differently is not a fix.
func TestSameAnswers(t *testing.T) {
	h := newTestServer()
	var got strings.Builder
	for _, q := range queries {
		fmt.Fprintf(&got, "%x %s\n", sha256.Sum256(serve(h, q)), q)
	}
	if *update {
		os.WriteFile("testdata/answers.txt", []byte(got.String()), 0o644)
	}
	want, err := os.ReadFile("testdata/answers.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != string(want) {
		t.Errorf("answers changed:\n%s\nwant:\n%s", got.String(), want)
	}
}

// BenchmarkSearch sends the load generator's eight queries through the whole
// server: routing, middleware, search and JSON. One op is all eight.
func BenchmarkSearch(b *testing.B) {
	h := newTestServer()
	for b.Loop() {
		for _, q := range queries {
			serve(h, q)
		}
	}
}

// TestAllocsPerRequest counts heap allocations per request, query by query.
// The count is the same on every run.
func TestAllocsPerRequest(t *testing.T) {
	h := newTestServer()
	total := 0.0
	for _, q := range queries {
		n := testing.AllocsPerRun(50, func() { serve(h, q) })
		t.Logf("%-40s %6.0f allocs", q, n)
		total += n
	}
	t.Logf("%-40s %6.0f allocs", "mean per request", total/float64(len(queries)))
}
