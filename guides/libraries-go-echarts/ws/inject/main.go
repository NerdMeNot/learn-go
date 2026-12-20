package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

// The label comes from a user, say a name typed into a survey.
const label = `</script><script>alert(1)</script>`

func newBar() *charts.Bar {
	bar := charts.NewBar()
	bar.SetGlobalOptions(charts.WithInitializationOpts(opts.Initialization{ChartID: "votes"}))
	bar.SetXAxis([]string{"Ann", label}).AddSeries("votes", []opts.BarData{{Value: 3}, {Value: 5}})
	return bar
}

func report(file, page string) {
	os.WriteFile(file, []byte(page), 0o644)
	fmt.Printf("%s: %d <script tags, %d </script> tags\n", file, strings.Count(page, "<script"), strings.Count(page, "</script>"))
	for _, line := range strings.Split(page, "\n") {
		if i := strings.Index(line, `"xAxis"`); i >= 0 {
			fmt.Println("  " + line[i:min(len(line), i+75)])
		}
	}
}

func main() {
	// 1. Straight from Render.
	var buf bytes.Buffer
	newBar().Render(&buf)
	report("render.html", buf.String())

	// 2. RenderSnippet gives us the pieces, and we build the page ourselves.
	snip := newBar().RenderSnippet()
	script := strings.TrimSpace(snip.Script)
	open := strings.Index(script, ">") + 1 // the end of <script type="text/javascript">
	body := strings.TrimSuffix(script[open:], "</script>")
	body = strings.ReplaceAll(body, "<", `\u003c`) // valid inside a JS string, and no longer a tag
	page := `<!DOCTYPE html><html><head>
<script src="/static/js/echarts.min.js"></script>
</head><body>` + snip.Element + script[:open] + body + "</script></body></html>"
	report("snippet.html", page)
}
