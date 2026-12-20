package main

import (
	"bytes"
	"fmt"
	"strings"
)

func main() {
	var b bytes.Buffer
	b.WriteString("hi")                    // WriteString is exported: fine
	fmt.Println(len(b.buf))                // buf is bytes.Buffer's own field
	fmt.Println(strings.explode("abc", 2)) // explode is strings' own helper
	c := bytes.Buffer{buf: []byte("x")}
	fmt.Println(c.String())
}
