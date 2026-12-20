package main

import (
	"context"
	"fmt"
)

type ctxKey int

const userKey ctxKey = 0

func main() {
	req, cancel := context.WithCancel(context.WithValue(context.Background(), userKey, "ana"))

	// Work that must finish even if the request is cancelled: an audit log write.
	audit := context.WithoutCancel(req)

	cancel() // the client hung up
	fmt.Println("request Err():", req.Err())
	fmt.Println("audit Err():  ", audit.Err())
	_, hasDeadline := audit.Deadline()
	fmt.Println("audit has a deadline:", hasDeadline)
	fmt.Println("audit still sees the user:", audit.Value(userKey))
}
