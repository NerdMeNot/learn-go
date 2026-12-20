// A key with a hyphen in it is an error in v1.5.1, and it stops the whole file.
package main

import (
	"fmt"

	"github.com/joho/godotenv"
)

func main() {
	for _, text := range []string{"API_KEY=abc", "API-KEY=abc", "FIRST=1\nSECOND-KEY=2\nTHIRD=3"} {
		env, err := godotenv.Unmarshal(text)
		fmt.Printf("%q\n  map: %v\n  err: %v\n", text, env, err)
	}
}
