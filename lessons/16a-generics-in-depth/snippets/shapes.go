package main

import (
	"fmt"
	"runtime"
)

type Celsius float64
type UserID int
type Point struct{ X, Y int }

// Code returns the start address of the machine code that runs Code[T].
//
//go:noinline
func Code[T any]() uintptr {
	pc, _, _, _ := runtime.Caller(0)
	return runtime.FuncForPC(pc).Entry()
}

func main() {
	calls := []struct {
		typ  string
		code uintptr
	}{
		{"int", Code[int]()},
		{"UserID", Code[UserID]()},
		{"float64", Code[float64]()},
		{"Celsius", Code[Celsius]()},
		{"string", Code[string]()},
		{"Point", Code[Point]()},
		{"*int", Code[*int]()},
		{"*string", Code[*string]()},
		{"*Point", Code[*Point]()},
		{"[]byte", Code[[]byte]()},
		{"[]Point", Code[[]Point]()},
		{"any", Code[any]()},
		{"fmt.Stringer", Code[fmt.Stringer]()},
	}
	// Number each distinct body in the order it is first seen. The addresses
	// themselves change from build to build; which calls share one do not.
	body := map[uintptr]int{}
	for _, c := range calls {
		if _, ok := body[c.code]; !ok {
			body[c.code] = len(body) + 1
		}
		fmt.Printf("Code[%-13s body %d\n", c.typ+"]", body[c.code])
	}
	fmt.Println("instantiations:", len(calls), " machine-code bodies:", len(body))
}
