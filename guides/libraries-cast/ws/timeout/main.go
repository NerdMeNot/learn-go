package main

import (
	"fmt"
	"time"

	"github.com/spf13/cast"
)

func main() {
	for _, in := range []any{"30s", "1m30s", "30", 30, 2.5, "1.5"} {
		d, err := cast.ToDurationE(in)
		fmt.Printf("ToDurationE(%#v) = %v, %v\n", in, d, err)
	}

	_, err := time.ParseDuration("30")
	fmt.Println("time.ParseDuration(\"30\") error:", err)
}
