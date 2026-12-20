package missing

type Order struct {
	ID    int
	Total int
}

type OrderView struct {
	ID       int
	Total    int
	Currency string
}

// goverter:converter
type Converter interface {
	Convert(source Order) OrderView
}
