package main

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"log"
	"runtime"
	"slices"
	"time"

	"github.com/davidbyttow/govips/v2/vips"
	"github.com/kovidgoyal/imaging"
	"golang.org/x/image/draw"

	"example.com/govipsdemo/internal/testimg"
)

const width, height = 800, 600

// Each of these takes a JPEG and returns a JPEG at quality 80 that fits in 800x600.

func withGovips(src []byte) []byte {
	img, err := vips.NewThumbnailFromBuffer(src, width, height, vips.InterestingNone)
	if err != nil {
		log.Fatal(err)
	}
	defer img.Close()
	out, _, err := img.ExportJpeg(&vips.JpegExportParams{Quality: 80})
	if err != nil {
		log.Fatal(err)
	}
	return out
}

func withImaging(src []byte) []byte {
	img, err := imaging.Decode(bytes.NewReader(src))
	if err != nil {
		log.Fatal(err)
	}
	small := imaging.Fit(img, width, height, imaging.Lanczos)
	var out bytes.Buffer
	if err := imaging.Encode(&out, small, imaging.JPEG, imaging.JPEGQuality(80)); err != nil {
		log.Fatal(err)
	}
	return out.Bytes()
}

func withXImage(src []byte) []byte {
	img, err := jpeg.Decode(bytes.NewReader(src))
	if err != nil {
		log.Fatal(err)
	}
	small := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(small, small.Bounds(), img, img.Bounds(), draw.Over, nil)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, small, &jpeg.Options{Quality: 80}); err != nil {
		log.Fatal(err)
	}
	return out.Bytes()
}

func main() {
	vips.LoggingSettings(nil, vips.LogLevelWarning)
	vips.Startup(nil)
	defer vips.Shutdown()

	src := testimg.JPEG(testimg.Photo(4000, 3000))
	fmt.Printf("input: 4000x3000 JPEG, %d bytes; output: JPEG quality 80 fitting %dx%d\n", len(src), width, height)
	fmt.Printf("machine: %d CPUs, GOMAXPROCS %d\n\n", runtime.NumCPU(), runtime.GOMAXPROCS(0))

	for _, c := range []struct {
		name string
		fn   func([]byte) []byte
	}{
		{"govips thumbnail", withGovips},
		{"imaging Fit, Lanczos", withImaging},
		{"x/image CatmullRom", withXImage},
	} {
		out := c.fn(src) // one warm-up run
		var times []time.Duration
		for range 9 {
			start := time.Now()
			c.fn(src)
			times = append(times, time.Since(start))
		}
		slices.Sort(times)
		fmt.Printf("%-22s median %4d ms of 9 runs, output %d bytes\n", c.name, times[4].Milliseconds(), len(out))
	}
}
