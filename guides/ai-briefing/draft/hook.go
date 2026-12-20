// Package hook delivers events to customers' webhook URLs.
package hook

import (
	"bytes"
	"fmt"
	"net/http"
	"time"
)

// Sender posts events to a customer's URL.
type Sender struct {
	Client *http.Client
	Sleep  func(time.Duration) // used between attempts; nil means time.Sleep
}

func (s *Sender) sleep(d time.Duration) {
	if s.Sleep != nil {
		s.Sleep(d)
		return
	}
	time.Sleep(d)
}

// Send posts body to url, retrying with exponential backoff.
func (s *Sender) Send(url string, body []byte) error {
	var err error
	wait := time.Second
	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 {
			s.sleep(wait)
			wait *= 2
		}
		if err = s.post(url, body); err == nil {
			return nil
		}
	}
	return err
}

func (s *Sender) post(url string, body []byte) error {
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
