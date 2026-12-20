// Package cards talks to the company that takes our card payments.
package cards

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

var ErrDeclined = errors.New("card declined")

type Client struct {
	URL string
}

func (c *Client) Charge(cents int) error {
	res, err := http.PostForm(c.URL+"/charges", url.Values{"amount": {strconv.Itoa(cents)}})
	if err != nil {
		return err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusPaymentRequired:
		return ErrDeclined
	default:
		return fmt.Errorf("charge: %s", res.Status)
	}
}
