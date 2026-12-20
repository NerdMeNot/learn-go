package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// WithDeadline takes a point in time; WithTimeout(d) is WithDeadline(time.Now().Add(d)).
	parent, cancel := context.WithDeadline(context.Background(), time.Now().Add(100*time.Millisecond))
	defer cancel()

	// A child asks for 10 seconds, but cannot outlive its parent.
	child, cancelChild := context.WithTimeout(parent, 10*time.Second)
	defer cancelChild()

	pd, _ := parent.Deadline()
	cd, _ := child.Deadline()
	fmt.Println("child's deadline is the parent's:", cd.Equal(pd))

	// A child with a shorter timeout keeps its own, earlier deadline.
	short, cancelShort := context.WithTimeout(parent, 10*time.Millisecond)
	defer cancelShort()
	sd, _ := short.Deadline()
	fmt.Println("short child's deadline is earlier:", sd.Before(pd))
}
