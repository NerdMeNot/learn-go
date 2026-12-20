package narrow

type Wide struct {
	Count int64
}

type Narrow struct {
	Count int32
}

// goverter:converter
type Converter interface {
	Convert(source Wide) Narrow
}
