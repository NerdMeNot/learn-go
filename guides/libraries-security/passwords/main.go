// Password hashing with golang.org/x/crypto: bcrypt, and argon2id with its parameters
// stored in the hash string.
package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	fmt.Println("== bcrypt")
	hash, err := bcrypt.GenerateFromPassword([]byte("correct horse battery staple"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	fmt.Printf("hash: %s... (%d bytes, cost %d)\n", hash[:7], len(hash), bcrypt.DefaultCost)
	fmt.Println("right password:", bcrypt.CompareHashAndPassword(hash, []byte("correct horse battery staple")))
	fmt.Println("wrong password:", bcrypt.CompareHashAndPassword(hash, []byte("Tr0ub4dor&3")))

	// Two hashes of the same password differ: each has its own random salt.
	again, _ := bcrypt.GenerateFromPassword([]byte("correct horse battery staple"), bcrypt.DefaultCost)
	fmt.Println("same hash twice:", string(hash) == string(again))

	fmt.Println("== argon2id")
	stored := hashArgon2id("correct horse battery staple")
	parts := strings.Split(stored, "$")
	fmt.Printf("hash: $%s$%s$%s$<salt, %d characters>$<hash, %d characters>\n",
		parts[1], parts[2], parts[3], len(parts[4]), len(parts[5]))
	for _, pw := range []string{"correct horse battery staple", "Tr0ub4dor&3"} {
		ok, err := verifyArgon2id(stored, pw)
		fmt.Printf("%q: %v %v\n", pw, ok, err)
	}
}

// RFC 9106's second recommended option, quoted in the argon2 package doc: time=3,
// memory=64 MiB, threads=4. The salt and key lengths are this program's choice.
const (
	argonTime    = 3
	argonMemory  = 64 * 1024 // KiB
	argonThreads = 4
	argonKeyLen  = 32
)

// hashArgon2id returns the PHC string format that other implementations read:
// $argon2id$v=19$m=65536,t=3,p=4$<salt>$<hash>, base64 without padding.
func hashArgon2id(password string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	b64 := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads, b64(salt), b64(key))
}

// verifyArgon2id reads the parameters back from the stored string, so hashes made with
// older parameters still verify after the constants change.
func verifyArgon2id(stored, password string) (bool, error) {
	parts := strings.Split(stored, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errors.New("not an argon2id hash")
	}
	var version int
	var memory, time uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, fmt.Errorf("unsupported version %q", parts[2])
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil {
		return false, err
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, err
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, err
	}
	got := argon2.IDKey([]byte(password), salt, time, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
