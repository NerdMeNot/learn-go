// The usual way in: read .env if there is one, then use the environment as normal.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// A missing .env is fine: in production the variables come from the platform.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatal(err)
	}

	for _, key := range []string{"PORT", "DATABASE_URL", "GREETING", "DEBUG"} {
		fmt.Printf("%-13s %q\n", key, os.Getenv(key))
	}
}
