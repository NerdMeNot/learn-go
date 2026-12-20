package main

import "fmt"

type File struct{ id int }

func open(id int) *File {
	fmt.Println("open", id)
	return &File{id}
}

func (f *File) Close() { fmt.Println("close", f.id) }

// The Go way: give each iteration its own function, so its defer runs at the
// end of that function, once per file.
func useOne(i int) {
	f := open(i)
	defer f.Close()
	fmt.Println("use", f.id)
}

func main() {
	for i := 1; i <= 3; i++ {
		useOne(i)
	}
	fmt.Println("end of main")
}
