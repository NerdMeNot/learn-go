package main

import (
	"fmt"

	"github.com/oklog/ulid/v2"
)

func main() {
	// What database/sql hands Scan for three rows: a value, NULL, a value.
	// A NULL column arrives as a nil src.
	rows := []any{
		"01ARZ3NDEKTSV4RRFFQ69G5FAV",
		nil,
		"01BX5ZZKBKACTAV9WEVGEMMVRZ",
	}

	fmt.Println("one variable, reused for every row:")
	var reused ulid.ULID
	for i, src := range rows {
		err := reused.Scan(src)
		fmt.Printf("  row %d: src=%-30v err=%v  id=%s\n", i+1, src, err, reused)
	}

	fmt.Println("a new variable for every row:")
	for i, src := range rows {
		var id ulid.ULID
		err := id.Scan(src)
		fmt.Printf("  row %d: src=%-30v err=%v  id=%s  IsZero=%v\n", i+1, src, err, id, id.IsZero())
	}

	// And going the other way, what a query would be given for an ID.
	v, err := reused.Value()
	fmt.Printf("\nValue() is a %T of %d bytes, err=%v\n", v, len(v.([]byte)), err)
}
