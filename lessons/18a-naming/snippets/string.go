package main

import "fmt"

type Temp struct{ Celsius float64 }

// String is the name fmt looks for.
func (t Temp) String() string {
	return fmt.Sprintf("%.1f°C", t.Celsius)
}

func main() {
	t := Temp{Celsius: 21.5}
	fmt.Println("in the kitchen:", t)
}
