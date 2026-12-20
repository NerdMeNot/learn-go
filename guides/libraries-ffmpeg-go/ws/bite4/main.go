// Filter a whole input and the audio is gone. Filter only .Video() and map the audio
// yourself, and it stays. ffprobe tells us which streams each file ended up with.
package main

import (
	"encoding/json"
	"fmt"
	"log"

	ffmpeg "github.com/u2takey/ffmpeg-go"
)

func streams(file string) []string {
	raw, err := ffmpeg.Probe(file)
	if err != nil {
		log.Fatal(err)
	}
	var res struct {
		Streams []struct {
			CodecType string `json:"codec_type"`
		} `json:"streams"`
	}
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		log.Fatal(err)
	}
	var types []string
	for _, s := range res.Streams {
		types = append(types, s.CodecType)
	}
	return types
}

func main() {
	log.SetFlags(0)
	scale := ffmpeg.Args{"160:-2"}
	opts := ffmpeg.KwArgs{"c:v": "libx264", "pix_fmt": "yuv420p", "c:a": "aac"}

	// clip.mp4 has a picture and a sound. Scale it the obvious way.
	err := ffmpeg.Input("clip.mp4").Filter("scale", scale).
		Output("obvious.mp4", opts).OverWriteOutput().Run()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("clip.mp4    ", streams("clip.mp4"))
	fmt.Println("obvious.mp4 ", streams("obvious.mp4"))

	// Scale the video, and hand the audio over untouched.
	in := ffmpeg.Input("clip.mp4")
	err = ffmpeg.Output([]*ffmpeg.Stream{in.Video().Filter("scale", scale), in.Audio()},
		"both.mp4", opts).OverWriteOutput().Run()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("both.mp4    ", streams("both.mp4"))
}
