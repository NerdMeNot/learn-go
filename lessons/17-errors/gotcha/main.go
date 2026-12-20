package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func loadConfig(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load config: %v", err)
	}
	return data, nil
}

func main() {
	data, err := loadConfig("app.json")
	if errors.Is(err, fs.ErrNotExist) {
		fmt.Println("no config file, using defaults")
		return
	}
	if err != nil {
		fmt.Println("giving up:", err)
		return
	}
	fmt.Println("config:", len(data), "bytes")
}
