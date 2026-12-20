package main

import (
	"bytes"
	"fmt"
	"os/exec"

	"github.com/kovidgoyal/imaging"
)

func main() {
	_, err := exec.LookPath("magick")
	fmt.Println("magick on this machine:", err)

	// Not an image in any format Go knows.
	_, err = imaging.Decode(bytes.NewReader([]byte("this is just some text, not a picture")))
	fmt.Println("Decode:", err)

	// Go's own decoders only.
	_, err = imaging.Decode(bytes.NewReader([]byte("this is just some text, not a picture")), imaging.Backends(imaging.GO_IMAGE))
	fmt.Println("Decode, GO_IMAGE only:", err)
}
