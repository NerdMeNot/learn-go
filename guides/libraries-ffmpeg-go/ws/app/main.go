// Make a three-second test clip with ffmpeg's own generators, cut one second out of it,
// shrink that, then ask ffprobe what we ended up with.
package main

import (
	"encoding/json"
	"fmt"
	"log"

	ffmpeg "github.com/u2takey/ffmpeg-go"
)

// probeResult is the slice of ffprobe's JSON that we care about.
type probeResult struct {
	Streams []struct {
		CodecType string `json:"codec_type"`
		CodecName string `json:"codec_name"`
		Width     int    `json:"width"`
		Height    int    `json:"height"`
		Duration  string `json:"duration"`
	} `json:"streams"`
}

func probe(file string) {
	raw, err := ffmpeg.Probe(file)
	if err != nil {
		log.Fatal(err)
	}
	var res probeResult
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		log.Fatal(err)
	}
	fmt.Println(file)
	for _, s := range res.Streams {
		size := ""
		if s.CodecType == "video" {
			size = fmt.Sprintf("%dx%d", s.Width, s.Height)
		}
		fmt.Printf("  %-5s %-5s %-8s %ss\n", s.CodecType, s.CodecName, size, s.Duration)
	}
}

func main() {
	log.SetFlags(0)

	// Two made-up inputs: a test picture and a 440 Hz tone, three seconds each.
	video := ffmpeg.Input("testsrc2=size=320x240:rate=25:duration=3", ffmpeg.KwArgs{"f": "lavfi"})
	audio := ffmpeg.Input("sine=frequency=440:duration=3", ffmpeg.KwArgs{"f": "lavfi"})
	err := ffmpeg.Output([]*ffmpeg.Stream{video, audio}, "clip.mp4",
		ffmpeg.KwArgs{"c:v": "libx264", "pix_fmt": "yuv420p", "c:a": "aac"}).
		OverWriteOutput().Run()
	if err != nil {
		log.Fatal(err)
	}

	// Start one second in, keep one second, make the picture 160 wide.
	in := ffmpeg.Input("clip.mp4", ffmpeg.KwArgs{"ss": 1})
	small := in.Video().Filter("scale", ffmpeg.Args{"160:-2"})
	err = ffmpeg.Output([]*ffmpeg.Stream{small, in.Audio()}, "small.mp4",
		ffmpeg.KwArgs{"t": 1, "c:v": "libx264", "pix_fmt": "yuv420p", "c:a": "aac"}).
		OverWriteOutput().Run()
	if err != nil {
		log.Fatal(err)
	}

	probe("clip.mp4")
	probe("small.mp4")
}
