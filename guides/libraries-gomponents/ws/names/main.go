package main

import (
	"fmt"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func main() {
	// Imagine this map came from a form, a config file or a JSON body.
	fields := map[string]string{
		`x onfocus=alert(1) autofocus`: "hi",
	}

	var attrs Group
	for name, value := range fields {
		attrs = append(attrs, Attr(name, value))
	}

	fmt.Println(Input(attrs))

	// Values are escaped, names are not.
	fmt.Println(Input(Attr("title", `"><script>alert(1)</script>`)))
}
