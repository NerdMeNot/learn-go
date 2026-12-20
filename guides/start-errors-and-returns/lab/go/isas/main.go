// errors.Is asks "is it this error?"; errors.As asks "is it this type?".
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func readConfig(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	return data, nil
}

func main() {
	_, err := readConfig("missing.toml")
	fmt.Println(err)

	fmt.Println("err == os.ErrNotExist:", err == os.ErrNotExist)
	fmt.Println("errors.Is(err, os.ErrNotExist):", errors.Is(err, os.ErrNotExist))

	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		fmt.Printf("PathError: Op=%q Path=%q Err=%q\n", pathErr.Op, pathErr.Path, pathErr.Err)
	}
}
