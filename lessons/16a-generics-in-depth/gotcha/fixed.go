package main

import (
	"fmt"
	"strconv"
)

type Celsius float64

func (c *Celsius) Set(s string) error {
	v, err := strconv.ParseFloat(s, 64)
	*c = Celsius(v)
	return err
}

// ParseAll takes the value type T, and PT, "a pointer to T with a Set method".
// The slice holds real T values, and PT(&out[i]) points at each one.
func ParseAll[T any, PT interface {
	*T
	Set(string) error
}](xs []string) ([]T, error) {
	out := make([]T, len(xs))
	for i, s := range xs {
		if err := PT(&out[i]).Set(s); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func main() {
	// PT is inferred from T: only Celsius is written.
	temps, err := ParseAll[Celsius]([]string{"21.5", "19"})
	fmt.Println(temps, err)
}
