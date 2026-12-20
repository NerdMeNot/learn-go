package temp

// Temp is a temperature in degrees Celsius.
type Temp struct {
	Celsius float64
}

// String makes Temp a fmt.Stringer, so fmt prints it as "21.5°C".
func (t Temp) String() string {
	panic("TODO: format t.Celsius with one decimal and °C (fmt.Sprintf with %.1f)")
}
