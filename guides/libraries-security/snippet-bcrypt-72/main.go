// bcrypt uses at most 72 bytes of a password.
package main

import (
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	// 72 bytes: the most bcrypt reads.
	long := strings.Repeat("a", 72)
	hash, err := bcrypt.GenerateFromPassword([]byte(long), bcrypt.MinCost)
	fmt.Println("hash 72 bytes:", err)

	// One byte more: refused when hashing.
	_, err = bcrypt.GenerateFromPassword([]byte(long+"b"), bcrypt.MinCost)
	fmt.Println("hash 73 bytes:", err)

	// But checking a longer password against the 72-byte hash?
	fmt.Println("compare 72 + \"b\":", bcrypt.CompareHashAndPassword(hash, []byte(long+"b")))
	fmt.Println("compare 72 + \"anything at all\":", bcrypt.CompareHashAndPassword(hash, []byte(long+"anything at all")))

	// 72 bytes is 18 characters of a four-byte script, such as emoji.
	emoji := strings.Repeat("🔑", 19)
	_, err = bcrypt.GenerateFromPassword([]byte(emoji), bcrypt.MinCost)
	fmt.Printf("hash %d characters, %d bytes: %v\n", len([]rune(emoji)), len(emoji), err)
}
