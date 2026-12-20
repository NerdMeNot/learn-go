package main

import "fmt"

type UserID int

func Describe[T ~int | ~string](v T) string {
	switch any(v).(type) {
	case int:
		return "a number"
	case string:
		return "a name"
	}
	return "unknown"
}

func main() {
	fmt.Println("42:", Describe(42))
	fmt.Println(`"ana":`, Describe("ana"))
	fmt.Println("UserID(7):", Describe(UserID(7))) // ~int let it in; case int does not match
}
