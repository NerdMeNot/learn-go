package conv

import "time"

type Input struct {
	Name string
	At   time.Time
}

type Output struct {
	Name string
	At   time.Time
}

// goverter:converter
// goverter:extend KeepTime
type Converter interface {
	Convert(source Input) Output
}

func KeepTime(t time.Time) time.Time {
	return t
}
