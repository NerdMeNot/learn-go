// A JWKS whose key has no "alg" member: jwx will not guess the algorithm unless asked.
package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"time"

	"github.com/lestrrat-go/jwx/v4/jwa"
	"github.com/lestrrat-go/jwx/v4/jwk"
	"github.com/lestrrat-go/jwx/v4/jws"
	jwxjwt "github.com/lestrrat-go/jwx/v4/jwt"
)

func main() {
	raw, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	priv, _ := jwk.Import[jwk.Key](raw)
	priv.Set(jwk.KeyIDKey, "key-2026-11") // a key id, but no "alg"
	pub, _ := jwk.PublicKeyOf(priv)
	keys := jwk.NewSet()
	keys.AddKey(pub)

	tok, _ := jwxjwt.NewBuilder().Subject("user-42").Expiration(time.Now().Add(time.Hour)).Build()
	valid, _ := jwxjwt.Sign(tok, jwxjwt.WithKey(jwa.RS256(), priv))

	der, _ := x509.MarshalPKIXPublicKey(&raw.PublicKey)
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	forged := forge("HS256", publicPEM, map[string]any{"sub": "admin", "exp": time.Now().Add(time.Hour).Unix()})

	for _, p := range []struct {
		name string
		opt  jwxjwt.ParseOption
	}{
		{"WithKeySet(keys)", jwxjwt.WithKeySet(keys)},
		{"WithKeySet(keys, jws.WithInferAlgorithmFromKey(true))", jwxjwt.WithKeySet(keys, jws.WithInferAlgorithmFromKey(true))},
	} {
		fmt.Println("==", p.name)
		for _, t := range []struct{ name, token string }{{"valid RS256", string(valid)}, {"HS256 forgery", forged}} {
			if _, err := jwxjwt.ParseString(t.token, p.opt); err != nil {
				fmt.Printf("%-14s rejected: %v\n", t.name, err)
			} else {
				fmt.Printf("%-14s accepted\n", t.name)
			}
		}
	}
}

// forge builds (as in the main jwx program) a token by hand, as an attacker would: base64url(header).base64url(claims),
// then an HMAC-SHA256 signature with key, or no signature for "none".
func forge(alg string, key []byte, claims map[string]any) string {
	enc := func(v any) string {
		b, _ := json.Marshal(v)
		return base64.RawURLEncoding.EncodeToString(b)
	}
	s := enc(map[string]string{"alg": alg, "typ": "JWT", "kid": "key-2026-11"}) + "." + enc(claims)
	if alg == "none" {
		return s + "."
	}
	m := hmac.New(sha256.New, key)
	m.Write([]byte(s))
	return s + "." + base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}
