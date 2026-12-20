package main

import (
	"fmt"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func main() {
	js := `if (a < b && name == "x") { go() }`

	fmt.Println("Text:", Script(Text(js)))
	fmt.Println("Raw: ", Script(Raw(js)))

	// the same call with something a user typed
	typed := `</script><script>steal()</script>`
	fmt.Println("Raw, with user input:", Script(Raw("var bio = '"+typed+"';")))
}
