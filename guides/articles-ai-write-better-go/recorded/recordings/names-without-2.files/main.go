package main

import (
	"fmt"
	"log"
)

func main() {
	names, err := LoadNames("names.txt")
	if err != nil {
		log.Fatal(err)
	}
	for _, name := range names {
		fmt.Println(name)
	}
}
