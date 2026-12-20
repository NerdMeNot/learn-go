package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// The cancel function is thrown away.
func ping() error {
	ctx, _ := context.WithTimeout(context.Background(), time.Second)
	return ctx.Err()
}

// The cancel function is called on one path but not the other.
func load(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	if id < 0 {
		return errors.New("bad id")
	}
	defer cancel()
	return ctx.Err()
}

func main() {
	fmt.Println("ping:", ping())
	fmt.Println("load:", load(-1))
}
