package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"

	"example.com/pdfdemo/testpdf"
)

func main() {
	ctx := context.Background()
	conf := model.NewStatelessConfiguration()

	dir, err := os.MkdirTemp("", "pdfs")
	check(err)
	defer os.RemoveAll(dir)
	invoice := filepath.Join(dir, "invoice.pdf")
	check(testpdf.Make(invoice, "Invoice", 1))
	before, err := os.ReadFile(invoice)
	check(err)

	draft := func() *model.Watermark {
		wm, err := api.TextWatermark(ctx, "DRAFT", "points:48, rot:45", true, false, types.POINTS, conf)
		check(err)
		return wm
	}
	report := func(label string) {
		after, err := os.ReadFile(invoice)
		check(err)
		stamped, err := api.HasWatermarksFile(ctx, invoice, conf)
		check(err)
		fmt.Printf("%s: invoice.pdf unchanged=%t, has a stamp=%t\n", label, bytes.Equal(before, after), stamped)
	}

	// 1. Give the result its own file name.
	check(api.AddWatermarksFile(ctx, invoice, filepath.Join(dir, "invoice-draft.pdf"), nil, draft(), conf))
	report("with an output name")

	// 2. Pass "" as the output name.
	check(api.AddWatermarksFile(ctx, invoice, "", nil, draft(), conf))
	report("with an empty output name")
}

func check(err error) {
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
