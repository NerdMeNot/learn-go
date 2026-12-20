package main

import (
	"bytes"
	"fmt"
	"log"
	"os/exec"

	"example.com/gosseractdemo/internal/scan"
)

func main() {
	img := scan.Lines(1,
		"INVOICE 2026-0417",
		"Plumbing repair      180.00",
		"Call-out fee          45.50",
		"Total due            225.50",
	)

	cmd := exec.Command("tesseract", "stdin", "stdout")
	cmd.Stdin = bytes.NewReader(scan.PNG(img))
	out, err := cmd.Output()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s", out)
}
