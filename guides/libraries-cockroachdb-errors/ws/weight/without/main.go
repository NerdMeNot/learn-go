package main

import (
	"errors"
	"fmt"
)

func main() {
	err := fmt.Errorf("saving: %w", errors.New("disk full"))
	fmt.Println(err)
}
