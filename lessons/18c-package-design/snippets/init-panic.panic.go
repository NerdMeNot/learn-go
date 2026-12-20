package main

import (
	"fmt"
	"os"
	"strconv"
)

var port int

// init reads the port from the environment. Nothing can catch its panic:
// it runs before main, and no caller is there to see an error.
func init() {
	p, err := strconv.Atoi(os.Getenv("APP_PORT"))
	if err != nil {
		panic(fmt.Sprintf("config: APP_PORT: %v", err))
	}
	port = p
}

func main() {
	fmt.Println("listening on", port)
}
