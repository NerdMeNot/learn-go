package main

import (
	"fmt"
	"os"
	"syscall"
)

func mode(name string) {
	info, err := os.Stat(name)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(info.Mode(), name)
}

func main() {
	umask := syscall.Umask(0) // read the umask (Unix only) and put it back
	syscall.Umask(umask)
	fmt.Printf("umask: %03o\n", umask)

	_ = os.RemoveAll("logs") // start afresh: WriteFile keeps an existing file's mode
	_ = os.Remove("private.txt")
	_ = os.Remove("shared.txt")

	data := []byte("hi\n")
	_ = os.WriteFile("shared.txt", data, 0o666) // asks for rw-rw-rw-
	_ = os.WriteFile("private.txt", data, 0o600)
	_ = os.MkdirAll("logs/2026", 0o755)
	mode("shared.txt")
	mode("private.txt")
	mode("logs/2026")

	_ = os.WriteFile("private.txt", data, 0o644) // the file exists: its mode stays
	mode("private.txt")
	_ = os.Chmod("private.txt", 0o644)
	mode("private.txt")
}
