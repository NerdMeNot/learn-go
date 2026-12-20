package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

// average of the order values in one day.
func average(total float64, orders int) float64 {
	return total / float64(orders)
}

// write renders a chart of the three averages to a file and prints the line
// of the page that holds the option.
func write(file string, data []opts.LineData) {
	line := charts.NewLine()
	line.SetGlobalOptions(charts.WithInitializationOpts(opts.Initialization{ChartID: "avg"}))
	line.SetXAxis([]string{"Mon", "Tue", "Wed"}).AddSeries("average order", data)

	var buf bytes.Buffer
	err := line.Render(&buf)
	fmt.Printf("%s: Render returned %v\n", file, err)
	os.WriteFile(file, buf.Bytes(), 0o644)

	sc := bufio.NewScanner(&buf)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		if t := strings.TrimSpace(sc.Text()); strings.HasPrefix(t, "let option_") {
			if len(t) > 80 {
				t = t[:80] + " ..."
			}
			fmt.Printf("%s: %s\n", file, t)
		}
	}
}

func main() {
	// Wednesday had no orders: 0 / 0.
	avg := []float64{12.5, 8.0, average(0, 0)}
	fmt.Println("Wednesday's average:", avg[2])

	_, err := json.Marshal(avg)
	fmt.Println("json.Marshal says:", err)

	data := make([]opts.LineData, len(avg))
	for i, v := range avg {
		data[i] = opts.LineData{Value: v}
	}
	write("nan.html", data)

	// The fix: say "no value" with nil, which becomes null.
	for i, v := range avg {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			data[i] = opts.LineData{Value: nil}
		}
	}
	write("fixed.html", data)
}
