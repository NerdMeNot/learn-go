package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/oklog/ulid/v2"
)

func main() {
	inputs := []struct{ what, s string }{
		{"a valid ULID", "01ARZ3NDEKTSV4RRFFQ69G5FAV"},
		{"the same, lower case", "01arz3ndektsv4rrffq69g5fav"},
		{"ends in !", "01ARZ3NDEKTSV4RRFFQ69G5FA!"},
		{"ends in U (not in the alphabet)", "01ARZ3NDEKTSV4RRFFQ69G5FAU"},
		{"26 dashes", strings.Repeat("-", 26)},
		{"starts with 8", "81ARZ3NDEKTSV4RRFFQ69G5FAV"},
		{"too short", "01ARZ3NDEK"},
	}

	fmt.Printf("%-32s %-28s %s\n", "", "Parse", "ParseStrict")
	for _, in := range inputs {
		loose, err1 := ulid.Parse(in.s)
		strict, err2 := ulid.ParseStrict(in.s)
		fmt.Printf("%-32s %-28s %s\n", in.what, show(loose, err1), show(strict, err2))
	}

	// The same thing through encoding/json.
	var order struct {
		ID ulid.ULID `json:"id"`
	}
	err := json.Unmarshal([]byte(`{"id": "01ARZ3NDEKTSV4RRFFQ69G5FA!"}`), &order)
	fmt.Println()
	fmt.Println("json.Unmarshal of an ID ending in !:", err, "->", order.ID)
}

func show(id ulid.ULID, err error) string {
	if err != nil {
		return "error: " + strings.TrimPrefix(err.Error(), "ulid: ")
	}
	return id.String()
}
