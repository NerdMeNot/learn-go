package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

func main() {
	bar := charts.NewBar()
	bar.SetGlobalOptions(
		charts.WithInitializationOpts(opts.Initialization{ChartID: "orders"}),
		charts.WithTitleOpts(opts.Title{Title: "Orders this week"}),
	)
	bar.SetXAxis([]string{"Mon", "Tue", "Wed", "Thu", "Fri"}).
		AddSeries("orders", []opts.BarData{
			{Value: 12}, {Value: 19}, {Value: 7}, {Value: 23}, {Value: 15},
		})

	f, err := os.Create("orders.html")
	if err != nil {
		fmt.Println(err)
		return
	}
	if err := bar.Render(f); err != nil {
		fmt.Println(err)
		return
	}
	f.Close()

	// Go has drawn nothing. Here is what it wrote instead.
	info, _ := os.Stat("orders.html")
	fmt.Println("orders.html:", info.Size(), "bytes")

	in, _ := os.Open("orders.html")
	defer in.Close()
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case strings.HasPrefix(line, "<script src="),
			strings.HasPrefix(line, `<div class="item"`),
			strings.HasPrefix(line, "let goecharts_"):
			fmt.Println(line)
		case strings.HasPrefix(line, "let option_"):
			fmt.Println(line[:100] + " ...")
		}
	}
}
