package trial

import (
	"context"
	"net/http"
	"time"
)

// SendReminder asks the mail service at url to send the reminder,
// and gives it ten seconds to answer.
func SendReminder(ctx context.Context, client *http.Client, url string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}
