// Find near-duplicate pictures: save a picture and six variations of it as JPEG
// files, read the folder back, hash every file three ways, and print how far
// each one is from the original.
package main

import (
	"fmt"
	"image"
	"image/jpeg"
	"log"
	"os"
	"path/filepath"

	"example.com/imghash/scene"
	"github.com/corona10/goimagehash"
)

type photo struct {
	name string
	img  image.Image
}

func main() {
	dir, err := os.MkdirTemp("", "photos")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	big := scene.Render(scene.Harbour, 1200, 800)
	photos := []photo{
		{"original.jpg", big},
		{"thumbnail.jpg", scene.Render(scene.Harbour, 240, 160)},
		{"squashed.jpg", scene.Recompress(big, 5)},
		{"brighter.jpg", scene.Brighter(big, 40)},
		{"watermarked.jpg", scene.Watermark(big)},
		{"cropped.jpg", scene.Crop(big)},
		{"night.jpg", scene.Render(scene.Night, 1200, 800)},
	}
	for _, p := range photos {
		f, err := os.Create(filepath.Join(dir, p.name))
		if err != nil {
			log.Fatal(err)
		}
		if err := jpeg.Encode(f, p.img, &jpeg.Options{Quality: 90}); err != nil {
			log.Fatal(err)
		}
		f.Close()
	}

	var base [3]*goimagehash.ImageHash
	for i, p := range photos {
		img := load(filepath.Join(dir, p.name))
		a, _ := goimagehash.AverageHash(img)
		d, _ := goimagehash.DifferenceHash(img)
		h, _ := goimagehash.PerceptionHash(img)
		hashes := [3]*goimagehash.ImageHash{a, d, h}
		if i == 0 {
			base = hashes
			fmt.Println("original.jpg:", a.ToString(), d.ToString(), h.ToString())
			fmt.Printf("\n%-16s %8s %11s %11s\n", "distance from it", "average", "difference", "perception")
			continue
		}
		fmt.Printf("%-16s", p.name)
		for k := range hashes {
			dist, err := base[k].Distance(hashes[k])
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf(" %*d", []int{8, 11, 11}[k], dist)
		}
		fmt.Println()
	}
}

func load(path string) image.Image {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	return img
}
