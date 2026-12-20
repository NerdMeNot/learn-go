package conv

type Cart struct {
	Items []string
}

type CartView struct {
	Items []string
}

// goverter:converter
type Safe interface {
	Convert(source Cart) CartView
}

// goverter:converter
// goverter:skipCopySameType
type Fast interface {
	Convert(source Cart) CartView
}
