package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"log"
)

func main() {
	key := make([]byte, 32)
	rand.Read(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		log.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		log.Fatal(err)
	}

	first := []byte("PAY alice 00100 USD")
	second := []byte("PIN for bob is 4921")

	nonce := make([]byte, gcm.NonceSize()) // all zeros, and used twice
	c1 := gcm.Seal(nil, nonce, first, nil)
	c2 := gcm.Seal(nil, nonce, second, nil)

	// An eavesdropper has c1, c2 and a guess at the first message. No key.
	leaked := make([]byte, len(first))
	subtle.XORBytes(leaked, c1[:len(first)], c2[:len(first)])
	subtle.XORBytes(leaked, leaked, first)
	fmt.Printf("recovered without the key: %s\n", leaked)

	// The fix: let the library pick a fresh nonce every time.
	safe, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		log.Fatal(err)
	}
	sealed := safe.Seal(nil, nil, first, nil)
	opened, err := safe.Open(nil, nil, sealed, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("opened with the key:       %s\n", opened)
}
