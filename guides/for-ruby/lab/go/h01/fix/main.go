package main

import (
	"fmt"
	"strings"
)

// Doubler is the duck: any type with a Double method fits, checked by the compiler.
type Doubler interface {
	Double() string
}

type Num int
type Text string

func (n Num) Double() string  { return fmt.Sprint(int(n) * 2) }
func (t Text) Double() string { return strings.Repeat(string(t), 2) }

func main() {
	for _, v := range []Doubler{Num(1), Text("2")} {
		fmt.Println(v.Double())
	}

	// With any, a type switch handles each type, and the default case the rest.
	for _, v := range []any{1, "2", 3.5} {
		switch x := v.(type) {
		case int:
			fmt.Println(x * 2)
		case string:
			fmt.Println(x + x)
		default:
			fmt.Printf("no rule for %T\n", x)
		}
	}
}
