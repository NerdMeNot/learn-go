// Read a three-column contact list where not everyone has a phone number.
package main

import (
	"fmt"
	"log"

	"github.com/xuri/excelize/v2"
)

func main() {
	f := excelize.NewFile()
	rows := [][]any{
		{"Name", "Email", "Phone"},
		{"Ada", "ada@example.com", "020 7946 0018"},
		{"Grace", "grace@example.com", ""},
		{"Barbara", "barbara@example.com", "020 7946 0733"},
	}
	for i, row := range rows {
		if err := f.SetSheetRow("Sheet1", fmt.Sprintf("A%d", i+1), &row); err != nil {
			log.Fatal(err)
		}
	}

	got, err := f.GetRows("Sheet1")
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range got {
		fmt.Printf("%d cells  %q\n", len(row), row)
	}

	fmt.Println("\nimporting...")
	for _, row := range got[1:] {
		name, email, phone := row[0], row[1], row[2]
		fmt.Printf("  %s <%s> %s\n", name, email, phone)
	}
}
