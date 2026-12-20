// Package scene draws two made-up pictures at any size, and the edits a photo
// goes through on its way around the internet.
package scene

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"math"
)

// A Picture says what colour it is at a point, with x and y from 0 to 1.
type Picture func(x, y float64) color.RGBA

// Harbour is a sky, a sun, a green hill and a white house.
func Harbour(x, y float64) color.RGBA {
	c := mix(color.RGBA{60, 110, 200, 255}, color.RGBA{170, 200, 240, 255}, y)
	if math.Hypot(x-0.72, y-0.28) < 0.09 {
		c = color.RGBA{255, 240, 180, 255}
	}
	if y > 0.62+0.12*math.Sin(x*5) {
		c = color.RGBA{30, 70, 40, 255}
	}
	if x > 0.15 && x < 0.30 && y > 0.50 && y < 0.64 {
		c = color.RGBA{240, 235, 225, 255}
	}
	return c
}

// Night is a dark sky, a moon, a tree and snow.
func Night(x, y float64) color.RGBA {
	c := mix(color.RGBA{10, 10, 40, 255}, color.RGBA{40, 40, 90, 255}, y)
	if math.Hypot(x-0.25, y-0.30) < 0.07 {
		c = color.RGBA{230, 230, 210, 255}
	}
	if x > 0.60 && x < 0.66 && y > 0.35 {
		c = color.RGBA{40, 30, 25, 255}
	}
	if y > 0.70 {
		c = color.RGBA{220, 225, 235, 255}
	}
	return c
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	f := func(p, q uint8) uint8 { return uint8(float64(p) + (float64(q)-float64(p))*t) }
	return color.RGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 255}
}

// Render draws p at w by h pixels.
func Render(p Picture, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for py := 0; py < h; py++ {
		for px := 0; px < w; px++ {
			img.SetRGBA(px, py, p((float64(px)+0.5)/float64(w), (float64(py)+0.5)/float64(h)))
		}
	}
	return img
}

// Recompress saves img as a JPEG at the given quality and reads it back.
func Recompress(img image.Image, quality int) image.Image {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		panic(err)
	}
	out, err := jpeg.Decode(&buf)
	if err != nil {
		panic(err)
	}
	return out
}

// Brighter adds delta to every colour channel.
func Brighter(img *image.RGBA, delta int) *image.RGBA {
	out := image.NewRGBA(img.Bounds())
	clamp := func(v int) uint8 { return uint8(min(255, max(0, v))) }
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			c := img.RGBAAt(x, y)
			out.SetRGBA(x, y, color.RGBA{clamp(int(c.R) + delta), clamp(int(c.G) + delta), clamp(int(c.B) + delta), 255})
		}
	}
	return out
}

// Watermark paints a white block over the bottom-right corner.
func Watermark(img *image.RGBA) *image.RGBA {
	out := image.NewRGBA(img.Bounds())
	copy(out.Pix, img.Pix)
	b := img.Bounds()
	for y := b.Dy() * 9 / 10; y < b.Dy(); y++ {
		for x := b.Dx() * 8 / 10; x < b.Dx(); x++ {
			out.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
		}
	}
	return out
}

// Crop cuts a tenth off every edge.
func Crop(img *image.RGBA) image.Image {
	b := img.Bounds()
	dx, dy := b.Dx()/10, b.Dy()/10
	return img.SubImage(image.Rect(dx, dy, b.Dx()-dx, b.Dy()-dy))
}

// Rotate turns img a quarter turn clockwise.
func Rotate(img *image.RGBA) *image.RGBA {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dy(), b.Dx()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			out.SetRGBA(b.Dy()-1-y, x, img.RGBAAt(x, y))
		}
	}
	return out
}

// Mirror flips img left to right.
func Mirror(img *image.RGBA) *image.RGBA {
	b := img.Bounds()
	out := image.NewRGBA(b)
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			out.SetRGBA(b.Dx()-1-x, y, img.RGBAAt(x, y))
		}
	}
	return out
}
