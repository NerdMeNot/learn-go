// A field that was renamed, and a field whose type doesn't match, are skipped. Copy returns nil.
package main

import (
	"fmt"

	"github.com/jinzhu/copier"
)

type Customer struct {
	Name  string
	Phone string
	Age   string
}

type CustomerView struct {
	Name      string
	Telephone string // renamed from Phone
	Age       int    // the source has a string
}

func main() {
	customer := Customer{Name: "Ada", Phone: "020 7946 0000", Age: "36"}

	var view CustomerView
	err := copier.Copy(&view, &customer)
	fmt.Printf("%+v\nerr = %v\n", view, err)
}
