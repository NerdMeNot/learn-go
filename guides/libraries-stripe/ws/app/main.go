package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/stripe/stripe-go/v87"
)

func main() {
	ctx := context.Background()

	// Without the Backends option, this client would talk to api.stripe.com.
	// Here it talks to stripe-mock, running on this machine.
	backends := stripe.NewBackendsWithConfig(&stripe.BackendConfig{
		URL: stripe.String("http://localhost:12111"),
	})
	sc := stripe.NewClient("sk_test_123", stripe.WithBackends(backends))

	cust, err := sc.V1Customers.Create(ctx, &stripe.CustomerCreateParams{
		Name:  stripe.String("Jenny Rosen"),
		Email: stripe.String("jenny@example.com"),
	})
	if err != nil {
		fmt.Println("create customer:", err)
		os.Exit(1)
	}
	fmt.Println("customer:", cust.ID, cust.Name, cust.Email)

	pi, err := sc.V1PaymentIntents.Create(ctx, &stripe.PaymentIntentCreateParams{
		Amount:   stripe.Int64(2000),
		Currency: stripe.String("usd"),
		Customer: stripe.String(cust.ID),
	})
	if err != nil {
		fmt.Println("create payment intent:", err)
		os.Exit(1)
	}
	fmt.Println("payment intent:", pi.ID, pi.Amount, pi.Currency, pi.Status)

	n := 0
	for c, err := range sc.V1Customers.List(ctx, &stripe.CustomerListParams{}).All(ctx) {
		if err != nil {
			fmt.Println("list:", err)
			break
		}
		n++
		fmt.Println("listed:", c.ID)
	}
	fmt.Println("customers listed:", n)

	// A parameter Stripe doesn't have. stripe-mock says no, the way the real API would.
	bad := &stripe.CustomerCreateParams{Email: stripe.String("jenny@example.com")}
	bad.AddExtra("favourite_colour", "green")
	_, err = sc.V1Customers.Create(ctx, bad)
	var serr *stripe.Error
	if errors.As(err, &serr) {
		fmt.Println("status:", serr.HTTPStatusCode, "type:", serr.Type)
		fmt.Println("message:", serr.Msg)
	}
}
