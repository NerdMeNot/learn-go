package main

import (
	"fmt"
	"strconv"

	"github.com/spf13/cast"
)

func main() {
	for _, s := range []string{"010", "0x1F", "1_000", "08", "8.9"} {
		a, aerr := strconv.Atoi(s)
		c, cerr := cast.ToIntE(s)
		fmt.Printf("%-6q Atoi = (%d, %v)\n       ToIntE = (%d, %v)\n", s, a, aerr, c, cerr)
	}

	fmt.Println()
	fmt.Println("ToInt8(300)           =", cast.ToInt8(300))
	fmt.Println("ToUint8(256)          =", cast.ToUint8(256))
	fmt.Println("ToInt16(70000)        =", cast.ToInt16(70000))
	fmt.Println(`ToInt32("3000000000") =`, cast.ToInt32("3000000000"))
	n, err := cast.ToUintE(-1)
	fmt.Println("ToUintE(-1)           =", n, err)
}
