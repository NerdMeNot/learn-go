package main

import "fmt"

type File struct{ id int }

func open(id int) *File {
	fmt.Println("open", id)
	return &File{id}
}

func (f *File) Close() { fmt.Println("close", f.id) }

// The same habit in Go: defer looks like a destructor, but it runs when the
// surrounding function returns, not when the loop body ends.
func main() {
	for i := 1; i <= 3; i++ {
		f := open(i)
		defer f.Close()
		fmt.Println("use", f.id)
	}
	fmt.Println("end of main")
}
