package main

import (
	"fmt"

	"os"
)

const perm = 0755

func describe(name string,
	count int) string {

	var greeting = "hello"

	result :=
		fmt.Sprintf("%s: %s, %d files, mode %o", name, greeting, count, perm)

	return result
}

func main() {

	_, err := fmt.Println(describe("gofumpt", 3))

	if err != nil {
		os.Exit(1)
	}

}
