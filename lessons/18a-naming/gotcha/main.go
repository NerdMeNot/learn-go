package main

import "fmt"

type Temp struct {
	celsius float64
}

// ToString formats the temperature for people.
func (t Temp) ToString() string {
	return fmt.Sprintf("%.1f°C", t.celsius)
}

func main() {
	t := Temp{celsius: 21.5}
	fmt.Println("temperature:", t)
}
