package main

import (
	"errors"
	"fmt"
)

type User struct {
	Name string
	Age  int
	Tags []string
}

func main() {
	u := User{"ana", 30, []string{"admin"}}
	fmt.Printf("%%v   %v\n", u)
	fmt.Printf("%%+v  %+v\n", u)
	fmt.Printf("%%#v  %#v\n", u)
	fmt.Printf("%%T   %T\n", u)
	fmt.Printf("&u   %v\n", &u) // a pointer to a struct prints as &{...}

	fmt.Printf("%%q   %q %q\n", "say \"hi\"\n", 'é')
	fmt.Printf("%%d   %d  %%x %x  %%b %b  %%o %o\n", 255, 255, 5, 8)
	fmt.Printf("%%x   %x (a string, as hex bytes)\n", "Go")
	fmt.Printf("%%f   %f  %%.2f %.2f  %%e %e  %%g %g\n", 3.5, 3.14159, 1234.5, 0.000012)
	fmt.Printf("%%t   %t\n", true)

	fmt.Printf("[%6.2f] [%-6s] [%6s] [%06d]\n", 3.14159, "go", "go", 42)
	fmt.Printf("[%*d] (width from an argument)\n", 5, 7)

	var m map[string]int
	var err error
	fmt.Printf("nil map %v, nil error %v, nil slice %v\n", m, err, []int(nil))

	err = fmt.Errorf("load: %w", errors.New("disk full"))
	fmt.Printf("%%w   %v\n", err)
}
