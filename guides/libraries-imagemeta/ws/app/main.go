package main

import (
	"fmt"
	"os"

	"example.com/imagemetademo/internal/photo"
	"github.com/evanoberholster/imagemeta"
)

func describe(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	ex, err := imagemeta.Decode(f)
	if err != nil {
		return err
	}

	fmt.Println(path)
	fmt.Println("  type    ", ex.ImageType)
	fmt.Printf("  camera   %s, %s\n", ex.IFD0.Make, ex.IFD0.Model)
	fmt.Println("  taken   ", ex.SelectedDate().Format("2006-01-02 15:04:05 -07:00"))
	fmt.Printf("  where    %.2f, %.2f\n", ex.GPS.Latitude(), ex.GPS.Longitude())
	fmt.Println("  turned  ", ex.IFD0.Orientation)
	if ex.ExifIFD.ISOSpeedRatings != 0 {
		fmt.Printf("  exposure f/%v, %v s, ISO %d, %s\n",
			ex.ExifIFD.FNumber, ex.ExifIFD.ExposureTime, ex.ExifIFD.ISOSpeedRatings, ex.ExifIFD.LensModel)
	}
	return nil
}

func main() {
	// A photo we made ourselves: a tiny grey JPEG with a few EXIF tags, taken near Big Ben.
	london := photo.Tags{
		Make: "NIKON CORPORATION", Model: "Z-Test",
		Taken: "2026:07:04 09:00:00", Offset: "+01:00",
		Orientation: 6,
		HasGPS:      true, Lat: 51.5007, Lon: -0.1246,
	}
	if err := os.WriteFile("london.jpg", photo.JPEG(london), 0o644); err != nil {
		fmt.Println(err)
		return
	}

	for _, path := range append([]string{"london.jpg"}, os.Args[1:]...) {
		if err := describe(path); err != nil {
			fmt.Println(path, "->", err)
		}
	}
}
