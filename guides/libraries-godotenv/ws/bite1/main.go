// A variable that is already set wins over the .env file, unless you ask for Overload.
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	load := godotenv.Load
	if len(os.Args) > 1 && os.Args[1] == "overload" {
		load = godotenv.Overload
	}
	if err := load(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("PORT is %q\n", os.Getenv("PORT"))
}
