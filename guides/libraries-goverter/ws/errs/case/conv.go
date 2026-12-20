package caseerr

type Row struct {
	Id   int
	Name string
}

type Item struct {
	ID   int
	Name string
}

// goverter:converter
type Converter interface {
	Convert(source Row) Item
}
