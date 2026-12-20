package main

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/components"
	"github.com/go-echarts/go-echarts/v2/opts"
)

// scripts returns the <script src=...> lines of a rendered page.
func scripts(page []byte) []string {
	var out []string
	for _, line := range strings.Split(string(page), "\n") {
		if line = strings.TrimSpace(line); strings.HasPrefix(line, "<script src=") {
			out = append(out, line)
		}
	}
	return out
}

func show(title string, page []byte) {
	fmt.Println(title)
	for _, s := range scripts(page) {
		fmt.Println("  ", s)
	}
}

func main() {
	var buf bytes.Buffer

	// 1. A bar chart, all defaults.
	bar := charts.NewBar()
	bar.SetXAxis([]string{"Mon", "Tue"}).AddSeries("orders", []opts.BarData{{Value: 1}, {Value: 2}})
	bar.Render(&buf)
	show("default bar chart:", buf.Bytes())

	// 2. A 3D bar chart.
	buf.Reset()
	bar3d := charts.NewBar3D()
	bar3d.AddSeries("orders", []opts.Chart3DData{{Value: []interface{}{0, 0, 1}}})
	bar3d.Render(&buf)
	show("3D bar chart:", buf.Bytes())

	// 3. A page with two charts, and your own assets host.
	buf.Reset()
	one := charts.NewBar()
	one.SetXAxis([]string{"Mon"}).AddSeries("orders", []opts.BarData{{Value: 1}})
	two := charts.NewLine()
	two.SetXAxis([]string{"Mon"}).AddSeries("orders", []opts.LineData{{Value: 1}})
	page := components.NewPage().SetAssetsHost("/static/js/").AddCharts(one, two)
	page.Render(&buf)
	show("page with two charts, assets host /static/js/:", buf.Bytes())
}
