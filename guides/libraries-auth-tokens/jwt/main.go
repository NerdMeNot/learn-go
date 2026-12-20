// Issuing and checking JWTs with github.com/golang-jwt/jwt/v5, and the forged tokens a
// verifier has to refuse.
package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func main() {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	now := time.Now()
	claims := func(aud string, exp time.Duration) jwt.RegisteredClaims {
		c := jwt.RegisteredClaims{Issuer: "https://auth.example.com", Subject: "user-42", Audience: jwt.ClaimStrings{aud}}
		if exp != 0 {
			c.ExpiresAt = jwt.NewNumericDate(now.Add(exp))
		}
		return c
	}
	sign := func(m jwt.SigningMethod, c jwt.Claims, k any) string {
		s, err := jwt.NewWithClaims(m, c).SignedString(k)
		if err != nil {
			panic(err)
		}
		return s
	}

	// The public key as PEM, which an attacker can download: it is public.
	der, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})

	tokens := []struct{ name, token string }{
		{"valid RS256", sign(jwt.SigningMethodRS256, claims("api", time.Hour), key)},
		{"alg none", sign(jwt.SigningMethodNone, claims("api", time.Hour), jwt.UnsafeAllowNoneSignatureType)},
		{"HS256 with public key", sign(jwt.SigningMethodHS256, claims("api", time.Hour), publicPEM)},
		{"expired", sign(jwt.SigningMethodRS256, claims("api", -time.Minute), key)},
		{"no exp", sign(jwt.SigningMethodRS256, claims("api", 0), key)},
		{"other audience", sign(jwt.SigningMethodRS256, claims("billing", time.Hour), key)},
	}

	// The verifier's key function returns the RSA public key whatever the token says.
	keyFunc := func(*jwt.Token) (any, error) { return &key.PublicKey, nil }

	// Defaults: signature and exp/nbf checked if present, nothing else.
	plain := jwt.NewParser()
	// The configuration this page recommends.
	strict := jwt.NewParser(
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer("https://auth.example.com"),
		jwt.WithAudience("api"),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(30*time.Second),
	)
	for _, p := range []struct {
		name   string
		parser *jwt.Parser
	}{{"default parser", plain}, {"strict parser", strict}} {
		fmt.Println("==", p.name)
		for _, t := range tokens {
			var c jwt.RegisteredClaims
			_, err := p.parser.ParseWithClaims(t.token, &c, keyFunc)
			if err != nil {
				fmt.Printf("%-22s rejected: %v\n", t.name, err)
			} else {
				fmt.Printf("%-22s accepted: sub=%s\n", t.name, c.Subject)
			}
		}
	}
}
