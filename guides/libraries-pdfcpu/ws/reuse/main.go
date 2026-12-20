package main

import (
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

	newStamp := func() *model.Watermark {
		wm, err := api.TextWatermark(ctx, "DRAFT", "points:48, rot:45", true, false, types.POINTS, conf)
		check(err)
		return wm
	}
	stampAll := func(label string, wm func() *model.Watermark, recycle bool) {
		fmt.Println(label)
		shared := wm()
		for _, name := range []string{"one", "two", "three"} {
			in := filepath.Join(dir, name+".pdf")
			out := filepath.Join(dir, name+"-"+label+".pdf")
			check(testpdf.Make(in, name, 1))
			w := shared
			if recycle {
				w.Recycle()
			}
			check(api.AddWatermarksFile(ctx, in, out, nil, w, conf))
			ok, err := api.HasWatermarksFile(ctx, out, conf)
			check(err)
			fmt.Printf("   %s: stamped=%t\n", name, ok)
		}
	}
	stampAll("shared", newStamp, false)
	stampAll("recycled", newStamp, true)
	fmt.Println("fresh")
	for _, name := range []string{"one", "two", "three"} {
		in := filepath.Join(dir, name+".pdf")
		out := filepath.Join(dir, name+"-fresh.pdf")
		check(api.AddWatermarksFile(ctx, in, out, nil, newStamp(), conf))
		ok, err := api.HasWatermarksFile(ctx, out, conf)
		check(err)
		fmt.Printf("   %s: stamped=%t\n", name, ok)
	}
}

func check(err error) {
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
