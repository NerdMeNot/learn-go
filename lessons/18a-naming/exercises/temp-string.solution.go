package temp

import "fmt"

// Temp is a temperature in degrees Celsius.
type Temp struct {
	Celsius float64
}

// String makes Temp a fmt.Stringer, so fmt prints it as "21.5°C".
func (t Temp) String() string {
	return fmt.Sprintf("%.1f°C", t.Celsius)
}
