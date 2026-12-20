package main

import (
	"fmt"
	"image"
	"image/color"

	"golang.org/x/image/draw"
)

// stripes makes a 64 x 64 image with one white column every `period` columns.
func stripes(period int) *image.Gray {
	m := image.NewGray(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x += period {
			m.SetGray(x, y, color.Gray{Y: 255})
		}
	}
	return m
}

func main() {
	scalers := []struct {
		name string
		s    draw.Scaler
	}{
		{"NearestNeighbor", draw.NearestNeighbor},
		{"ApproxBiLinear", draw.ApproxBiLinear},
		{"BiLinear", draw.BiLinear},
		{"CatmullRom", draw.CatmullRom},
	}
	// Think of a brick wall, a striped shirt or a screenshot of text.
	for _, period := range []int{2, 3, 5} {
		src := stripes(period)
		fmt.Printf("one white column in every %d (average brightness %.1f)\n", period, average(src))
		for _, sc := range scalers {
			// Shrink 8 times in each direction.
			dst := image.NewGray(image.Rect(0, 0, 8, 8))
			sc.s.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
			fmt.Printf("  %-16s %v  average %.1f\n", sc.name, dst.Pix[:8], average(dst))
		}
	}
}

func average(m *image.Gray) float64 {
	sum := 0
	for _, p := range m.Pix {
		sum += int(p)
	}
	return float64(sum) / float64(len(m.Pix))
}
