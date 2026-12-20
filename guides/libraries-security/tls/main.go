// What a TLS connection made with the standard library's defaults negotiates.
package main

import (
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
)

func main() {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hello over %s", tls.VersionName(r.TLS.Version))
	}))
	srv.Config.ErrorLog = log.New(io.Discard, "", 0) // the client side prints each failure
	srv.StartTLS()
	defer srv.Close()

	// A client that trusts the test server's certificate, with everything else in its
	// tls.Config left at the default; change sets the version limits to try.
	client := func(change func(*tls.Config)) *http.Client {
		tr := srv.Client().Transport.(*http.Transport).Clone()
		change(tr.TLSClientConfig)
		return &http.Client{Transport: tr}
	}
	get := func(name string, c *http.Client) {
		resp, err := c.Get(srv.URL)
		if err != nil {
			err = err.(*url.Error).Err // drop "Get https://127.0.0.1:<port>:", which changes
			fmt.Printf("%-22s error: %v\n", name, err)
			return
		}
		defer resp.Body.Close()
		st := resp.TLS
		fmt.Printf("%-22s %s, %s, key exchange %s\n", name, tls.VersionName(st.Version),
			tls.CipherSuiteName(st.CipherSuite), st.CurveID)
	}
	get("defaults:", client(func(*tls.Config) {}))

	// A client that only speaks TLS 1.2 still connects: 1.2 is the default minimum.
	get("client max TLS 1.2:", client(func(c *tls.Config) { c.MaxVersion = tls.VersionTLS12 }))

	// A client that offers at most TLS 1.1 is refused by the server's default.
	get("client max TLS 1.1:", client(func(c *tls.Config) {
		c.MinVersion, c.MaxVersion = tls.VersionTLS10, tls.VersionTLS11
	}))

	// http.DefaultClient checks the certificate against the system's roots.
	get("http.DefaultClient:", http.DefaultClient)
}
