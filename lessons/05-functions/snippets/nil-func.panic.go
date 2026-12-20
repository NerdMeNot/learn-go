package main

import "fmt"

type Button struct {
	Label   string
	OnClick func()
}

func main() {
	b := Button{Label: "Save"} // OnClick was never set: it is nil
	fmt.Println("has handler:", b.OnClick != nil)
	b.OnClick()
}
