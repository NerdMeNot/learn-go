// Package testpdf writes small PDFs for the examples to work on.
package testpdf

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// Make writes a PDF with the given number of pages to path. Each page has
// one line of text on it: "<title>, page <n>".
func Make(path, title string, pages int) error {
	spec := map[string]any{}
	for n := 1; n <= pages; n++ {
		line := map[string]any{
			"value": fmt.Sprintf("%s, page %d", title, n),
			"pos":   []int{60, 700},
			"font":  map[string]any{"name": "Helvetica", "size": 24},
		}
		spec[strconv.Itoa(n)] = map[string]any{
			"content": map[string]any{"text": []any{line}},
		}
	}
	js, err := json.Marshal(map[string]any{"pages": spec})
	if err != nil {
		return err
	}

	var out bytes.Buffer
	conf := model.NewStatelessConfiguration()
	if err := api.Create(context.Background(), nil, bytes.NewReader(js), &out, conf); err != nil {
		return err
	}
	return os.WriteFile(path, out.Bytes(), 0o644)
}
