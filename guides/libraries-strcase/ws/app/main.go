package main

import (
	"fmt"

	"github.com/iancoleman/strcase"
)

func main() {
	// Go field names on the way out: a database column, an environment
	// variable, a command-line flag and a dotted config key.
	for _, field := range []string{"UserName", "CreatedAt", "ShippingAddress", "HTTPPort"} {
		fmt.Printf("%-16s column=%-17s env=%-17s flag=%-17s key=%s\n", field,
			strcase.ToSnake(field),
			strcase.ToScreamingSnake(field),
			strcase.ToKebab(field),
			strcase.ToDelimited(field, '.'))
	}

	// And a column name coming back in.
	fmt.Println()
	for _, column := range []string{"user_id", "created_at", "shipping-address"} {
		fmt.Printf("%-17s ToCamel=%-16s ToLowerCamel=%s\n", column,
			strcase.ToCamel(column),
			strcase.ToLowerCamel(column))
	}

	// The README's own example string, which is a bit of everything.
	fmt.Println()
	mixed := "AnyKind of_string"
	fmt.Println(strcase.ToSnake(mixed), strcase.ToKebab(mixed), strcase.ToCamel(mixed))
	fmt.Println(strcase.ToSnakeWithIgnore(mixed+".v2", "."))
}
