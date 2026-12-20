package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"

	"example.com/pdfdemo/testpdf"
)

func main() {
	ctx := context.Background()

	dir, err := os.MkdirTemp("", "pdfs")
	check(err)
	defer os.RemoveAll(dir)
	page := filepath.Join(dir, "page.pdf")
	check(testpdf.Make(page, "Page", 1))

	cases := []struct {
		text, font string
		stateless  bool
	}{
		{"café", "Helvetica", true},
		{"Zażółć", "Helvetica", true},
		{"こんにちは", "Helvetica", true},
		{"Zażółć", "Roboto-Regular", true},
		{"Zażółć", "Roboto-Regular", false},
		{"こんにちは", "Roboto-Regular", false},
	}
	for _, c := range cases {
		conf := model.NewStatelessConfiguration()
		if !c.stateless {
			conf = model.NewDefaultConfiguration()
		}
		fmt.Printf("%s in %s (stateless=%t)\n", c.text, c.font, c.stateless)

		wm, err := api.TextWatermark(ctx, c.text, "font:"+c.font+", points:30", true, false, types.POINTS, conf)
		if err != nil {
			fmt.Println("   error:", err)
			continue
		}
		out := filepath.Join(dir, "stamped.pdf")
		check(api.AddWatermarksFile(ctx, page, out, nil, wm, conf))
		fmt.Printf("   no error, the stamp draws: %q\n", stampText(ctx, out))
	}
}

// stampText returns the string the stamp's drawing instructions show.
func stampText(ctx context.Context, path string) string {
	pdf, err := api.ReadContextFile(ctx, path)
	check(err)
	var nrs []int
	for nr := range pdf.Table {
		nrs = append(nrs, nr)
	}
	sort.Ints(nrs)
	for _, nr := range nrs {
		sd, ok := pdf.Table[nr].Object.(types.StreamDict)
		if !ok || sd.Dict["Subtype"] == nil || sd.Dict["Subtype"].String() != "Form" {
			continue
		}
		check(sd.Decode())
		_, rest, _ := strings.Cut(string(sd.Content), " Tr ")
		text, _, _ := strings.Cut(rest, " Tj")
		return text
	}
	return ""
}

func check(err error) {
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
