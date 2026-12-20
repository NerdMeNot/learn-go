// One scaled picture, written to two files. ffmpeg itself is fine with that; ffmpeg-go
// panics unless you say Split() first. Run it with the argument "split" for the fix.
package main

import (
	"fmt"
	"log"
	"os"

	ffmpeg "github.com/u2takey/ffmpeg-go"
)

func main() {
	log.SetFlags(0)
	ffmpeg.LogCompiledCommand = false

	scaled := ffmpeg.Input("clip.mp4").Video().Filter("scale", ffmpeg.Args{"160:-2"})
	first, second := scaled, scaled

	if len(os.Args) > 1 && os.Args[1] == "split" {
		parts := scaled.Split()
		first, second = parts.Get("0"), parts.Get("1")
	}

	out1 := first.Output("one.mp4", ffmpeg.KwArgs{"c:v": "libx264", "pix_fmt": "yuv420p"})
	out2 := second.Output("two.gif")
	err := ffmpeg.MergeOutputs(out1, out2).OverWriteOutput().Run()
	fmt.Println("run returned:", err)
}
