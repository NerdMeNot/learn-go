// Two ways ffmpeg can refuse to work, and what Run() says about each. The second one
// is a surprise: ffmpeg declines to overwrite a file and Run() returns nil.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	ffmpeg "github.com/u2takey/ffmpeg-go"
)

// duration asks ffprobe how long a file is.
func duration(file string) string {
	raw, err := ffmpeg.Probe(file)
	if err != nil {
		log.Fatal(err)
	}
	var res struct {
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		log.Fatal(err)
	}
	return res.Format.Duration + "s"
}

// lastLines is the end of what ffmpeg wrote to stderr.
func lastLines(stderr *bytes.Buffer, n int) string {
	lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return "    " + strings.Join(lines, "\n    ")
}

func main() {
	ffmpeg.LogCompiledCommand = false

	// 1. An input that isn't there.
	missing := func() *ffmpeg.Stream {
		return ffmpeg.Input("missing.mp4").Output("out.mp4").OverWriteOutput()
	}
	fmt.Println("missing input, Run() returned:", missing().Run())

	var stderr bytes.Buffer
	_ = missing().WithErrorOutput(&stderr).Run()
	fmt.Println("what ffmpeg said:\n" + lastLines(&stderr, 2))

	// 2. An output that is already there: short.mp4 is one second long,
	// and we want it replaced by the whole three-second clip.
	err := ffmpeg.Input("clip.mp4").Output("short.mp4", ffmpeg.KwArgs{"t": 1, "c": "copy"}).
		OverWriteOutput().Run()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("\nshort.mp4 is", duration("short.mp4"), "long")

	replace := func() *ffmpeg.Stream {
		return ffmpeg.Input("clip.mp4").Output("short.mp4", ffmpeg.KwArgs{"c": "copy"})
	}
	err = replace().Run()
	fmt.Println("replace it without OverWriteOutput(), Run() returned:", err)
	fmt.Println("short.mp4 is now", duration("short.mp4"), "long")

	stderr.Reset()
	_ = replace().WithErrorOutput(&stderr).Run()
	fmt.Println("what ffmpeg said:\n" + lastLines(&stderr, 2))

	err = replace().OverWriteOutput().Run()
	fmt.Println("with OverWriteOutput(), Run() returned:", err)
	fmt.Println("short.mp4 is now", duration("short.mp4"), "long")
}
