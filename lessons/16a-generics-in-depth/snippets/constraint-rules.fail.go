package main

import (
	"fmt"
	"strconv"
)

// A union may not contain an interface with methods, or comparable.
type IntOrStringer interface{ int | fmt.Stringer }
type ComparableOrInt interface{ comparable | int }

// Two types written on separate lines must both hold: nothing is int AND string.
type Nothing interface {
	int
	string
}

func Use[T Nothing](x T) {}

type ID interface {
	~int | ~int64
	String() string
}

func Next[T ID](id T) T { return id + 1 }

type UserID int

func (u UserID) String() string { return strconv.Itoa(int(u)) }

func main() {
	Use(1)
	fmt.Println(Next(UserID(1)), Next(41)) // a plain int has no String method
}
