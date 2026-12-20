// Package hook delivers events to customers' webhook URLs.
package hook

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"
)

const maxAttempts = 3 // Send runs inside a request handler, so keep the total wait short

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

// Send posts body to url. It tries again after a network error, a 429 or a 5xx,
// up to three attempts in all, waiting 1s and then 2s. Every attempt carries the
// same Idempotency-Key, which the receiver uses to drop duplicates. Any other
// status is final: the receiver understood us and said no.
func (s *Sender) Send(url string, body []byte) error {
	key, err := newKey()
	if err != nil {
		return err
	}
	var last error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		retry, err := s.post(url, body, key)
		if err == nil {
			return nil
		}
		last = err
		if !retry {
			return err
		}
		if attempt < maxAttempts {
			s.sleep(time.Duration(attempt) * time.Second)
		}
	}
	return fmt.Errorf("webhook %s: gave up after %d attempts: %w", url, maxAttempts, last)
}

// post makes one attempt and says whether a second attempt could help.
func (s *Sender) post(url string, body []byte, key string) (retry bool, err error) {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	resp, err := s.Client.Do(req)
	if err != nil {
		return true, err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode/100 == 2:
		return false, nil
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		return true, fmt.Errorf("webhook %s: status %d", url, resp.StatusCode)
	default:
		return false, fmt.Errorf("webhook %s: status %d", url, resp.StatusCode)
	}
}

func newKey() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
