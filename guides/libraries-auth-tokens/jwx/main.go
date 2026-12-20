// Verifying JWTs against an issuer's published key set (JWKS) with
// github.com/lestrrat-go/jwx/v4, and the same forged tokens as the golang-jwt program
// (made by hand here, so this program depends on jwx alone).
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
	"io"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/lestrrat-go/jwx/v4/jwa"
	"github.com/lestrrat-go/jwx/v4/jwk"
	jwxjwt "github.com/lestrrat-go/jwx/v4/jwt"
)

func main() {
	// The issuer: an RSA key with a key id, and its public half served as a JWKS.
	raw, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	priv, err := jwk.Import[jwk.Key](raw)
	if err != nil {
		panic(err)
	}
	priv.Set(jwk.KeyIDKey, "key-2026-11")
	priv.Set(jwk.AlgorithmKey, jwa.RS256())
	pub, err := jwk.PublicKeyOf(priv)
	if err != nil {
		panic(err)
	}
	set := jwk.NewSet()
	set.AddKey(pub)
	issuer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(set)
	}))
	defer issuer.Close()

	sign := func(aud string, exp time.Duration) string {
		b := jwxjwt.NewBuilder().Issuer("https://auth.example.com").Subject("user-42").Audience([]string{aud})
		if exp != 0 {
			b = b.Expiration(time.Now().Add(exp))
		}
		tok, err := b.Build()
		if err != nil {
			panic(err)
		}
		s, err := jwxjwt.Sign(tok, jwxjwt.WithKey(jwa.RS256(), priv))
		if err != nil {
			panic(err)
		}
		return string(s)
	}
	// The forged tokens: the attacker knows the public key, which is public.
	der, _ := x509.MarshalPKIXPublicKey(&raw.PublicKey)
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	admin := map[string]any{"iss": "https://auth.example.com", "sub": "admin", "aud": "api", "exp": time.Now().Add(time.Hour).Unix()}
	tokens := []struct{ name, token string }{
		{"valid RS256", sign("api", time.Hour)},
		{"alg none", forge("none", nil, admin)},
		{"HS256 with public key", forge("HS256", publicPEM, admin)},
		{"expired", sign("api", -time.Minute)},
		{"no exp", sign("api", 0)},
		{"other audience", sign("billing", time.Hour)},
	}

	// The verifier: fetch the key set once (a real service refreshes it), then parse.
	resp, err := http.Get(issuer.URL)
	if err != nil {
		panic(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	keys, err := jwk.Parse(body)
	if err != nil {
		panic(err)
	}
	fmt.Println("fetched", keys.Len(), "key from the JWKS")

	for _, p := range []struct {
		name string
		opts []jwxjwt.ParseOption
	}{
		{"key set only", []jwxjwt.ParseOption{jwxjwt.WithKeySet(keys)}},
		{"key set + iss, aud, exp required", []jwxjwt.ParseOption{
			jwxjwt.WithKeySet(keys),
			jwxjwt.WithIssuer("https://auth.example.com"),
			jwxjwt.WithAudience("api"),
			jwxjwt.WithRequiredClaim(jwxjwt.ExpirationKey),
			jwxjwt.WithAcceptableSkew(30 * time.Second),
		}},
	} {
		fmt.Println("==", p.name)
		for _, t := range tokens {
			tok, err := jwxjwt.ParseString(t.token, p.opts...)
			if err != nil {
				fmt.Printf("%-22s rejected: %v\n", t.name, err)
				continue
			}
			sub, _ := tok.Subject()
			fmt.Printf("%-22s accepted: sub=%s\n", t.name, sub)
		}
	}
}

// forge builds a token by hand, as an attacker would: base64url(header).base64url(claims),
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
