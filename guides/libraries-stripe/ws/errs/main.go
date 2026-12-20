package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"

	"github.com/stripe/stripe-go/v87"
)

// This is a stand-in, not Stripe: one 402 answer shaped like the card_error
// in Stripe's API reference. It includes the PaymentIntent, which is what the
// SDK's Error type has a field for. The secret in it is made up.
const declined = `{"error":{
  "type":"card_error",
  "code":"card_declined",
  "decline_code":"insufficient_funds",
  "message":"Your card has insufficient funds.",
  "payment_intent":{
    "id":"pi_demo",
    "object":"payment_intent",
    "amount":2000,
    "currency":"usd",
    "client_secret":"pi_demo_secret_made_up_for_this_page",
    "status":"requires_payment_method"
  }
}}`

// libraryLog prints only what stripe-go says about a declined request.
type libraryLog struct{}

func (libraryLog) Debugf(string, ...any) {}
func (libraryLog) Warnf(string, ...any)  {}
func (libraryLog) Errorf(format string, v ...any) {
	fmt.Println("stripe-go logged:", secretIn(fmt.Sprintf(format, v...)))
}
func (libraryLog) Infof(format string, v ...any) {
	if strings.HasPrefix(format, "User-compelled") {
		fmt.Println("stripe-go logged:", secretIn(fmt.Sprintf(format, v...)))
	}
}

// secretIn cuts a long log line down to the one part we are looking at.
var secret = regexp.MustCompile(`"client_secret":"[^"]*"`)

func secretIn(line string) string {
	return fmt.Sprintf("a line %d characters long, containing %s", len(line), secret.FindString(line))
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Request-Id", "req_demo123")
		w.WriteHeader(http.StatusPaymentRequired)
		fmt.Fprint(w, declined)
	}))
	defer srv.Close()

	backends := stripe.NewBackendsWithConfig(&stripe.BackendConfig{
		URL:           stripe.String(srv.URL),
		LeveledLogger: libraryLog{},
	})
	sc := stripe.NewClient("sk_test_123", stripe.WithBackends(backends))

	_, err := sc.V1PaymentIntents.Create(context.Background(), &stripe.PaymentIntentCreateParams{
		Amount:   stripe.Int64(2000),
		Currency: stripe.String("usd"),
	})

	fmt.Println()
	fmt.Println("your log line:", secretIn(err.Error()))

	fmt.Println()
	var serr *stripe.Error
	if errors.As(err, &serr) {
		fmt.Println("what to log instead:")
		fmt.Println("  type:", serr.Type)
		fmt.Println("  code:", serr.Code)
		fmt.Println("  decline_code:", serr.DeclineCode)
		fmt.Println("  status:", serr.HTTPStatusCode)
		fmt.Println("  request id:", serr.RequestID)
	}
}
