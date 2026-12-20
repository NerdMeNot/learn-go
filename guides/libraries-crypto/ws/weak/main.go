package main

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"fmt"
)

func main() {
	// No salt and a single round. Both are terrible ideas.
	for _, user := range []string{"alice", "bob"} {
		key, err := pbkdf2.Key(sha256.New, "hunter2", nil, 1, 32)
		fmt.Printf("%-5s err=%v hash=%x\n", user, err, key[:12])
	}
}
