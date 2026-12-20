package main

import "github.com/pdfcpu/pdfcpu/pkg/api"

func main() {
	err := api.MergeCreateFile([]string{"a.pdf", "b.pdf"}, "out.pdf", false, nil)
	if err != nil {
		panic(err)
	}
}
