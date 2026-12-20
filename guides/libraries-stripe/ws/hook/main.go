package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"
)

const secret = "whsec_made_up_for_this_page"

// sign does what Stripe does on its side, using the SDK's own test helper.
// These events are made by this program. None of them came from Stripe.
func sign(body []byte) string {
	return webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{
		Payload: body,
		Secret:  secret,
	}).Header
}

func event(apiVersion string) []byte {
	return []byte(fmt.Sprintf(`{"id":"evt_demo","object":"event","api_version":%q,"type":"payment_intent.succeeded","data":{"object":{"id":"pi_demo"}}}`, apiVersion))
}

func main() {
	fmt.Println("this SDK expects API version", stripe.APIVersion)
	fmt.Println()

	body := event(stripe.APIVersion)
	e, err := webhook.ConstructEvent(body, sign(body), secret)
	fmt.Println("1. same API version:", e.Type, err)

	// The api_version in v86.4.2's api_version.go.
	old := event("2026-08-26.dahlia")
	_, err = webhook.ConstructEvent(old, sign(old), secret)
	fmt.Println()
	fmt.Println("2. an event from the previous major version's API:")
	fmt.Println("  ", err)

	e, err = webhook.ConstructEventWithOptions(old, sign(old), secret, webhook.ConstructEventOptions{
		IgnoreAPIVersionMismatch: true,
	})
	fmt.Println()
	fmt.Println("3. the same event, with IgnoreAPIVersionMismatch:", e.Type, err)

	var pretty bytes.Buffer
	if err := json.Indent(&pretty, body, "", "  "); err != nil {
		fmt.Println(err)
		return
	}
	_, err = webhook.ConstructEvent(pretty.Bytes(), sign(body), secret)
	fmt.Println()
	fmt.Println("4. the right event, re-indented after it was signed:", err)
	fmt.Println("   no valid signature:", errors.Is(err, webhook.ErrNoValidSignature))

	stale := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{
		Payload:   body,
		Secret:    secret,
		Timestamp: time.Now().Add(-10 * time.Minute),
	})
	_, err = webhook.ConstructEvent(body, stale.Header, secret)
	fmt.Println()
	fmt.Println("5. signed ten minutes ago:", err)
}
