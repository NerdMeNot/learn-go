package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/getsentry/sentry-go"
	sentryhttp "github.com/getsentry/sentry-go/http"
)

var errDeclined = errors.New("card declined")

func main() {
	// The DSN is the address of your Sentry project. Here it comes from the
	// environment; if it is empty the SDK starts but sends nothing.
	err := sentry.Init(sentry.ClientOptions{
		Dsn:         os.Getenv("SENTRY_DSN"),
		Release:     "shop@1.0.0",
		Environment: "demo",
	})
	if err != nil {
		log.Fatalf("sentry.Init: %v", err)
	}
	defer sentry.Flush(2 * time.Second)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "7" {
			// Use the hub that the middleware put on this request.
			hub := sentry.GetHubFromContext(r.Context())
			hub.WithScope(func(scope *sentry.Scope) {
				scope.SetTag("order", id)
				hub.CaptureException(fmt.Errorf("charging order %s: %w", id, errDeclined))
			})
			http.Error(w, "payment failed", http.StatusPaymentRequired)
			return
		}
		fmt.Fprintf(w, "order %s is fine\n", id)
	})
	mux.HandleFunc("GET /boom", func(w http.ResponseWriter, r *http.Request) {
		var prices map[string]int
		prices["tea"] = 3 // assignment to a nil map panics
	})

	// Repanic: true lets net/http finish dealing with the panic after Sentry has seen it.
	handler := sentryhttp.New(sentryhttp.Options{Repanic: true}).Handle(mux)

	fmt.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
