package main

import (
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

func main() {
	// LoadConfiguration returns the problem as an error.
	_, err := api.LoadConfiguration(api.ConfigurationOptions{})
	fmt.Println("LoadConfiguration:", err)

	// NewAESConfiguration has no error to return.
	defer func() {
		fmt.Println("NewAESConfiguration panicked:", recover())
	}()
	model.NewAESConfiguration("open", "boss", 256)
	fmt.Println("NewAESConfiguration worked")
}
