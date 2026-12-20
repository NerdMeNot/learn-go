package main

import (
	"fmt"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func main() {
	fmt.Println(Img(Src("cat.png"), Alt("a cat"), Text("Our cat, Biscuit")))
	fmt.Println(Div(Img(Src("cat.png")), Text("Our cat, Biscuit")))
	fmt.Println(Br(Text("a line break with text in it")))
}
