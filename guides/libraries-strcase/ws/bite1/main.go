package main

import (
	"fmt"

	"github.com/iancoleman/strcase"
)

func main() {
	// Names that have a number in them.
	for _, name := range []string{"S3Bucket", "Base64Encode", "OAuth2Token", "ipv4Address", "Version2", "UserID"} {
		fmt.Printf("%-13s snake=%-16s kebab=%-16s env=%s\n", name,
			strcase.ToSnake(name),
			strcase.ToKebab(name),
			strcase.ToScreamingSnake(name))
	}
}
