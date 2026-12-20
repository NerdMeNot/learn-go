package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/stripe/stripe-go/v87"
)

// This is a stand-in, not Stripe. It sends back charges shaped the way
// Stripe's expanding-objects page describes: "customer" is an ID unless the
// request asks for it to be expanded, and null when there is no customer.
func handler(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/v1/charges/ch_with_customer":
		if strings.Contains(r.URL.RawQuery, "expand") {
			fmt.Fprint(w, `{"id":"ch_with_customer","object":"charge","customer":{"id":"cus_9","object":"customer","email":"jenny@example.com"}}`)
			return
		}
		fmt.Fprint(w, `{"id":"ch_with_customer","object":"charge","customer":"cus_9"}`)
	case "/v1/charges/ch_guest":
		fmt.Fprint(w, `{"id":"ch_guest","object":"charge","customer":null}`)
	default:
		http.NotFound(w, r)
	}
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()
	backends := stripe.NewBackendsWithConfig(&stripe.BackendConfig{URL: stripe.String(srv.URL)})
	sc := stripe.NewClient("sk_test_123", stripe.WithBackends(backends))
	ctx := context.Background()

	ch, _ := sc.V1Charges.Retrieve(ctx, "ch_with_customer", nil)
	fmt.Printf("plain:    id=%q email=%q\n", ch.Customer.ID, ch.Customer.Email)

	params := &stripe.ChargeRetrieveParams{}
	params.AddExpand("customer")
	ch, _ = sc.V1Charges.Retrieve(ctx, "ch_with_customer", params)
	fmt.Printf("expanded: id=%q email=%q\n", ch.Customer.ID, ch.Customer.Email)

	guest, _ := sc.V1Charges.Retrieve(ctx, "ch_guest", nil)
	fmt.Println("guest customer is nil:", guest.Customer == nil)

	fmt.Println("now the way most code reads it:")
	fmt.Println(guest.Customer.ID)
}
