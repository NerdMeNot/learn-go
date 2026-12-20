// The README's example, with a file that is not a picture.
package main

import (
	"bytes"
	"fmt"
	"image/jpeg"

	"example.com/imghash/scene"
	"github.com/corona10/goimagehash"
)

func main() {
	var buf bytes.Buffer
	jpeg.Encode(&buf, scene.Render(scene.Harbour, 300, 200), nil)

	img1, _ := jpeg.Decode(&buf)
	img2, _ := jpeg.Decode(bytes.NewReader([]byte("this is not a jpeg")))
	fmt.Println("second picture is nil:", img2 == nil)

	hash1, _ := goimagehash.AverageHash(img1)
	hash2, _ := goimagehash.AverageHash(img2)
	distance, _ := hash1.Distance(hash2)
	fmt.Println("Distance between images:", distance)
}
