package main

import (
	"bytes"
	"fmt"

	"example.com/imagemetademo/internal/photo"
	"github.com/evanoberholster/imagemeta"
	"github.com/evanoberholster/imagemeta/meta/exif"
)

func main() {
	photos := map[string]photo.Tags{
		"with a location": {Make: "Canon", HasGPS: true, Lat: 51.5007, Lon: -0.1246},
		"without":         {Make: "Canon"},
	}
	for _, name := range []string{"with a location", "without"} {
		ex, err := imagemeta.Decode(bytes.NewReader(photo.JPEG(photos[name])))
		if err != nil {
			fmt.Println(err)
			continue
		}
		hasGPS := ex.GPS.GPSVersion != exif.GPSVersionUnknown
		fmt.Printf("%-16s lat %7.4f  lon %7.4f  GPSVersion %q  has GPS: %v\n",
			name, ex.GPS.Latitude(), ex.GPS.Longitude(), ex.GPS.GPSVersion.String(), hasGPS)
	}
}
