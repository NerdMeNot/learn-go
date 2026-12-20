package main

import (
	"context"
	"fmt"

	"github.com/tmc/langchaingo/tools"
)

func main() {
	calc := tools.Calculator{}
	for _, expr := range []string{"2 * 10", "2 ^ 10", "2 ** 10", "pow(2, 10)", "10 / 4", "7 // 2"} {
		out, err := calc.Call(context.Background(), expr)
		fmt.Printf("%-11s -> %s (err: %v)\n", expr, out, err)
	}
}
