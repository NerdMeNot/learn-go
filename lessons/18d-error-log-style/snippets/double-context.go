package main

import (
	"fmt"
	"os"
)

// Each layer says what it was doing, but this one repeats what os.Open already said.
func openRepeated(path string) error {
	_, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	return nil
}

// This one adds only what os.Open could not know: why the file was being opened.
func openWithContext(path string) error {
	_, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	return nil
}

func main() {
	fmt.Println("repeated:", openRepeated("app.json"))
	fmt.Println("context: ", openWithContext("app.json"))
	fmt.Println("vague:   ", fmt.Errorf("failed to load config: error: %w", openWithContext("app.json")))
}
