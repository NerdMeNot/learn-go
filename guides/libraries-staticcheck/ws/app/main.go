package main

import (
	"errors"
	"fmt"
	"io/ioutil"
	"os"
)

func readNote(path string) (string, error) {
	f, err := os.Open(path)
	defer f.Close()
	if err != nil {
		return "", err
	}
	b, err := ioutil.ReadAll(f)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func check(name string) error {
	if name == "" {
		return errors.New("Name is empty")
	}
	return nil
}

func isReady(ok bool) bool {
	if ok == true {
		return true
	}
	return false
}

func unusedHelper() {}

func main() {
	note, err := readNote("note.txt")
	if err != nil {
		fmt.Println("no note:", err)
	}
	fmt.Println(note, check(""), isReady(true))
}
