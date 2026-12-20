package main

import "fmt"

func describe(v any) string {
	switch x := v.(type) { // x has the type of the matching case
	case nil:
		return "nothing"
	case int:
		return fmt.Sprintf("int %d, doubled %d", x, x*2)
	case string:
		return fmt.Sprintf("string %q, %d bytes", x, len(x))
	case []int:
		return fmt.Sprintf("slice of %d ints", len(x))
	default:
		return fmt.Sprintf("something else: %v", x)
	}
}

func main() {
	for _, v := range []any{42, "héllo", []int{1, 2, 3}, nil, 2.5} {
		fmt.Println(describe(v))
	}

	var v any = "hi"
	s, ok := v.(string) // a type assertion, with "comma ok"
	fmt.Println("string?", s, ok)
	n, ok := v.(int)
	fmt.Println("int?", n, ok)
}
