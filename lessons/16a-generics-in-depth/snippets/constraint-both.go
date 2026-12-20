package main

import (
	"fmt"
	"strconv"
)

// ID asks for both: an integer underlying type (so + works) and a String method.
type ID interface {
	~int | ~int64
	String() string
}

type UserID int

func (u UserID) String() string { return "user-" + strconv.Itoa(int(u)) }

type OrderID int64

func (o OrderID) String() string { return "order-" + strconv.FormatInt(int64(o), 10) }

// Next adds 1 (from the type set) and can print the result (from the method).
func Next[T ID](id T) (T, string) {
	n := id + 1
	return n, n.String()
}

func main() {
	u, s := Next(UserID(41))
	fmt.Printf("%v %T %s\n", u, u, s)
	o, s := Next(OrderID(9))
	fmt.Printf("%v %T %s\n", o, o, s)
}
