package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
)

// OWASP asks for this many rounds with PBKDF2 and SHA-256.
const rounds = 600_000

var b64 = base64.RawStdEncoding

// hashPassword returns one string to save in the database: rounds$salt$hash.
func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	rand.Read(salt)
	key, err := pbkdf2.Key(sha256.New, password, salt, rounds, 32)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d$%s$%s", rounds, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// checkPassword hashes the guess the same way and compares the two hashes.
func checkPassword(password, stored string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 3 {
		return false
	}
	n, err1 := strconv.Atoi(parts[0])
	salt, err2 := b64.DecodeString(parts[1])
	want, err3 := b64.DecodeString(parts[2])
	// A damaged row with an empty hash must not match every password.
	if errors.Join(err1, err2, err3) != nil || len(want) != 32 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, n, len(want))
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}

func main() {
	for range 2 {
		stored, err := hashPassword("correct horse")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("stored:", stored)
		fmt.Println("  right password:", checkPassword("correct horse", stored))
		fmt.Println("  wrong password:", checkPassword("correct house", stored))
	}
}
