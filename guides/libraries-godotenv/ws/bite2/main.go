// A bcrypt-style hash is full of dollar signs. godotenv treats $NAME as a variable to fill in.
package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
)

const file = `
HASH_BARE=$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy
HASH_DOUBLE="$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"
HASH_SINGLE='$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy'
`

func main() {
	env, err := godotenv.Unmarshal(file)
	if err != nil {
		log.Fatal(err)
	}
	for _, key := range []string{"HASH_BARE", "HASH_DOUBLE", "HASH_SINGLE"} {
		fmt.Printf("%-12s %s\n", key, env[key])
	}
}
