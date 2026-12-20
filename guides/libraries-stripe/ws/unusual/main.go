package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/stripe/stripe-go/v87"
)

// A stand-in that writes down the headers of every request it gets.
type recorder struct{ seen []http.Header }

func (r *recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.seen = append(r.seen, req.Header.Clone())
	w.Header().Set("Request-Id", fmt.Sprintf("req_demo%d", len(r.seen)))
	fmt.Fprint(w, `{"id":"cus_1","object":"customer"}`)
}

func keys(m map[string]any) string {
	var names []string
	for k := range m {
		names = append(names, k)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

func main() {
	// An empty home folder, so we can see what the library puts in it.
	home, _ := os.MkdirTemp("", "home")
	defer os.RemoveAll(home)
	os.Setenv("HOME", home)
	os.Unsetenv("XDG_CONFIG_HOME")

	rec := &recorder{}
	srv := httptest.NewServer(rec)
	defer srv.Close()

	config := &stripe.BackendConfig{URL: stripe.String(srv.URL)}
	if len(os.Args) > 1 && os.Args[1] == "off" {
		config.EnableTelemetry = stripe.Bool(false)
	}
	sc := stripe.NewClient("sk_test_123", stripe.WithBackends(stripe.NewBackendsWithConfig(config)))

	for range 2 {
		sc.V1Customers.Create(context.Background(), &stripe.CustomerCreateParams{})
	}

	h := rec.seen[0]
	fmt.Println("User-Agent:", h.Get("User-Agent"))

	var ua map[string]any
	json.Unmarshal([]byte(h.Get("X-Stripe-Client-User-Agent")), &ua)
	fmt.Println("X-Stripe-Client-User-Agent has:", keys(ua))
	fmt.Println("  lang_version:", ua["lang_version"])
	fmt.Println("  platform:", ua["platform"])
	fmt.Println("  ai_agent:", ua["ai_agent"])

	for i, h := range rec.seen {
		var t struct {
			Last map[string]any `json:"last_request_metrics"`
		}
		json.Unmarshal([]byte(h.Get("X-Stripe-Client-Telemetry")), &t)
		if t.Last == nil {
			fmt.Printf("request %d: no X-Stripe-Client-Telemetry header\n", i+1)
			continue
		}
		fmt.Printf("request %d: telemetry about the one before: %s\n", i+1, keys(t.Last))
		fmt.Println("  request_id:", t.Last["request_id"], "http_status:", t.Last["http_status"])
	}

	files, _ := filepath.Glob(filepath.Join(home, ".config", "stripe", "*"))
	fmt.Println()
	if len(files) == 0 {
		fmt.Println("files the library wrote under ~/.config/stripe: none")
	}
	for _, f := range files {
		data, _ := os.ReadFile(f)
		rel, _ := filepath.Rel(home, f)
		fmt.Printf("file written: ~/%s (%d bytes)\n", rel, len(data))
		fmt.Println("  its contents are what the header sent as telemetry_id:", string(data) == ua["telemetry_id"])
	}
}
