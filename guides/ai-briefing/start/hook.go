// Package hook delivers events to customers' webhook URLs.
package hook

import (
	"bytes"
	"fmt"
	"net/http"
)

// Sender posts events to a customer's URL.
type Sender struct {
	Client *http.Client
}

// Send posts body to url once. Any status outside 2xx is an error.
func (s *Sender) Send(url string, body []byte) error {
	resp, err := s.Client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("webhook %s: status %d", url, resp.StatusCode)
	}
	return nil
}
