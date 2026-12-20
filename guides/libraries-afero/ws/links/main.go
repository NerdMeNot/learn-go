package main

import (
	"fmt"

	"github.com/spf13/afero"
)

func main() {
	mem := afero.NewMemMapFs()
	_, ok := mem.(afero.Linker)
	fmt.Println("MemMapFs can make symlinks:", ok)

	_, ok = afero.NewOsFs().(afero.Linker)
	fmt.Println("OsFs can make symlinks:    ", ok)

	// A wrapper always has the method, and asks the filesystem underneath.
	wrapped := afero.NewBasePathFs(mem, "/data")
	l, ok := wrapped.(afero.Linker)
	fmt.Println("BasePathFs has the method: ", ok)
	fmt.Println(l.SymlinkIfPossible("/a", "/b"))
}
