package plain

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
type Converter interface {
	Convert(source Post) PostView
}
