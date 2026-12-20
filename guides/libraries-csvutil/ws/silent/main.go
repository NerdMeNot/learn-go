package main

import (
	"encoding/csv"
	"fmt"
	"strings"

	"github.com/jszwec/csvutil"
)

type Customer struct {
	Name  string `csv:"name"`
	Seats int    `csv:"seats"`
}

func main() {
	// The first file starts with a byte order mark, the second has "Name" with a capital.
	files := map[string]string{
		"with a BOM":   "\ufeffname,seats\nAda,3\n",
		"capital Name": "Name,seats\nAda,3\n",
	}
	for _, label := range []string{"with a BOM", "capital Name"} {
		var customers []Customer
		err := csvutil.Unmarshal([]byte(files[label]), &customers)
		fmt.Printf("%-13s error: %v, result: %+v\n", label, err, customers)
	}

	dec, _ := csvutil.NewDecoder(csv.NewReader(strings.NewReader(files["with a BOM"])))
	fmt.Printf("first header: %q\n", dec.Header()[0])

	dec.DisallowMissingColumns = true
	var c Customer
	fmt.Println("DisallowMissingColumns:", dec.Decode(&c))
}
