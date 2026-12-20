package fixed

import "time"

type Post struct {
	Title     string
	CreatedAt time.Time
}

type PostView struct {
	Title     string
	CreatedAt time.Time
}

// goverter:converter
// goverter:extend KeepTime
type Converter interface {
	Convert(source Post) PostView
}

// KeepTime hands the time back as it is. A time.Time can't be changed
// from outside, so sharing it is safe.
func KeepTime(t time.Time) time.Time {
	return t
}
