package conv

type Input struct {
	Name string
}

type Output struct {
	Name string
}

// goverter:converter
type Converter interface {
	Convert(source Input) Output
}
