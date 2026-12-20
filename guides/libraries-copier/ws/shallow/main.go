// Copy shares slices and maps with the source. DeepCopy: true gives the copy its own.
package main

import (
	"fmt"

	"github.com/jinzhu/copier"
)

type Address struct {
	City string
}

type Account struct {
	Name  string
	Tags  []string
	Prefs map[string]string
	Home  *Address
}

type AccountView struct {
	Name  string
	Tags  []string
	Prefs map[string]string
	Home  *Address
}

func newAccount() Account {
	return Account{
		Name:  "Ada",
		Tags:  []string{"admin"},
		Prefs: map[string]string{"theme": "dark"},
		Home:  &Address{City: "London"},
	}
}

func try(label string, opt copier.Option) {
	account := newAccount()
	var view AccountView
	if err := copier.CopyWithOption(&view, &account, opt); err != nil {
		fmt.Println(label, "error:", err)
		return
	}

	view.Tags[0] = "guest"
	view.Prefs["theme"] = "light"
	view.Home.City = "Paris"

	fmt.Printf("%-18s original is now: tags=%v prefs=%v city=%s\n",
		label, account.Tags, account.Prefs, account.Home.City)
}

func main() {
	try("Copy", copier.Option{})
	try("DeepCopy: true", copier.Option{DeepCopy: true})
}
