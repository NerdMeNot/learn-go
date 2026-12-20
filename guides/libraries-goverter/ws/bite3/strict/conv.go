package strict

type Profile struct {
	Name     string
	Nickname *string
}

type ProfileView struct {
	Name     string
	Nickname string
}

// goverter:converter
type Converter interface {
	Convert(source Profile) ProfileView
}
