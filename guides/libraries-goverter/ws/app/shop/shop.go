package shop

type User struct {
	ID           int
	Name         string
	Email        string
	PasswordHash string
	Address      Address
	Tags         []string
}

type Address struct {
	Street string
	City   string
}

type UserView struct {
	ID    int
	Name  string
	Email string
	City  string
	Tags  []string
}

// goverter:converter
type Converter interface {
	// goverter:map Address.City City
	ToView(source User) UserView
	ToViews(source []User) []UserView
}
