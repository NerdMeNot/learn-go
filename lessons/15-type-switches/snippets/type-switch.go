package main

import "fmt"

type Celsius int

func kind(v any) string {
	switch x := v.(type) {
	case int, int64:
		// Several types in one case: x keeps the type any.
		return fmt.Sprintf("a whole number (%T)", x)
	case float64:
		return fmt.Sprintf("a float, rounded %.0f", x) // x is a float64 here
	case nil:
		return "nil"
	default:
		return fmt.Sprintf("not a number (%T)", x)
	}
}

func main() {
	for _, v := range []any{7, int64(7), 7.6, nil, "7", Celsius(7)} {
		fmt.Println(kind(v))
	}
}
