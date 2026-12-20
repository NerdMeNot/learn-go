// Random secrets and comparing them, with the standard library only.
package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
)

func main() {
	// A session id or API key: rand.Text (Go 1.24+) returns 26 base32 characters,
	// 130 bits of randomness.
	token := rand.Text()
	fmt.Println("rand.Text length:", len(token))
	fmt.Println("only base32 letters:", strings.Trim(token, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") == "")

	// Raw key bytes: rand.Read never returns an error since Go 1.24.
	key := make([]byte, 32)
	rand.Read(key)
	fmt.Println("key bytes:", len(key), "base64url:", len(base64.RawURLEncoding.EncodeToString(key)), "characters")

	// Signing a value so a client cannot change it: HMAC-SHA256.
	sign := func(msg string) []byte {
		m := hmac.New(sha256.New, key)
		m.Write([]byte(msg))
		return m.Sum(nil)
	}
	good := sign("user=42")
	fmt.Println("signature ok:", hmac.Equal(good, sign("user=42")))
	fmt.Println("tampered ok:", hmac.Equal(good, sign("user=1")))

	// Comparing a secret the client sent with the stored one: constant time.
	stored := []byte(token)
	fmt.Println("same token:", subtle.ConstantTimeCompare(stored, []byte(token)) == 1)
	fmt.Println("other token:", subtle.ConstantTimeCompare(stored, []byte(rand.Text())) == 1)
}
