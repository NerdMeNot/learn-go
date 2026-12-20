package main

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"log"

	"github.com/fogleman/gg"
)

func main() {
	dc := gg.NewContext(40, 20)
	dc.SetRGB(0, 0, 0)
	dc.DrawCircle(20, 10, 6)
	dc.Fill()
	report("new context", dc)

	dc = gg.NewContext(40, 20)
	dc.SetRGB(1, 1, 1)
	dc.Clear()
	dc.SetRGB(0, 0, 0)
	dc.DrawCircle(20, 10, 6)
	dc.Fill()
	report("after Clear to white", dc)
}

// report prints the top-left pixel of the canvas as it is, and as it comes
// back after being saved as a JPEG (which has no transparency).
func report(label string, dc *gg.Context) {
	r, g, b, a := dc.Image().At(0, 0).RGBA()
	fmt.Printf("%-22s corner in the PNG:  r=%d g=%d b=%d alpha=%d\n", label, r>>8, g>>8, b>>8, a>>8)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dc.Image(), nil); err != nil {
		log.Fatal(err)
	}
	back, err := jpeg.Decode(&buf)
	if err != nil {
		log.Fatal(err)
	}
	r, g, b, _ = back.At(0, 0).RGBA()
	fmt.Printf("%-22s corner in the JPEG: r=%d g=%d b=%d\n", "", r>>8, g>>8, b>>8)
}
