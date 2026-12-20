package main

import (
	"fmt"

	"go.uber.org/dig"
)

type Store struct{}

type AuditLog struct{}

func NewStore() *Store {
	fmt.Println("constructor: store ready")
	return &Store{}
}

func NewAuditLog() *AuditLog {
	fmt.Println("constructor: audit log opened")
	return &AuditLog{}
}

func main() {
	c := dig.New()
	fmt.Println(c.Provide(NewStore), c.Provide(NewAuditLog))
	fmt.Println("both provided, nothing has run")

	fmt.Println(c.Invoke(func(*Store) { fmt.Println("invoke: used the store") }))
	fmt.Println("the audit log was never asked for")

	fmt.Println(c.Invoke(func(*AuditLog) { fmt.Println("invoke: used the audit log") }))
}
