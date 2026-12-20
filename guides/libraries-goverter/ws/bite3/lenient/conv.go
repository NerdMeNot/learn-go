package lenient

type Profile struct {
	Name     string
	Nickname *string
}

type ProfileView struct {
	Name     string
	Nickname string
}

// goverter:converter
// goverter:useZeroValueOnPointerInconsistency
type Converter interface {
	Convert(source Profile) ProfileView
}
