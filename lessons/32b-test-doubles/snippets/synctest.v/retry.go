package retry

import (
	"errors"
	"time"
)

// Do calls f until it succeeds, waiting 1s, 2s, 4s... between tries, up to attempts tries.
func Do(attempts int, f func() error) error {
	wait := time.Second
	var err error
	for i := range attempts {
		if err = f(); err == nil {
			return nil
		}
		if i < attempts-1 {
			time.Sleep(wait)
			wait *= 2
		}
	}
	return errors.Join(errors.New("retry: giving up"), err)
}
