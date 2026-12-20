package main

import "fmt"

type Temp struct {
	celsius float64
}

// String makes Temp a fmt.Stringer: fmt calls it to print a Temp.
func (t Temp) String() string {
	return fmt.Sprintf("%.1f°C", t.celsius)
}

func main() {
	t := Temp{celsius: 21.5}
	fmt.Println("temperature:", t)
}
