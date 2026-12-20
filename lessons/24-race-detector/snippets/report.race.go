package main

import (
	"fmt"
	"time"
)

var balance int

func deposit(amount int) {
	balance = balance + amount
}

func main() {
	go deposit(100)
	time.Sleep(100 * time.Millisecond) // long enough, surely?
	fmt.Println("balance:", balance)
}
