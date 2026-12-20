// An ffmpeg switch with no value, like -an (no audio). What does a bool turn into?
package main

import (
	"bytes"
	"fmt"
	"log"
	"strings"

	ffmpeg "github.com/u2takey/ffmpeg-go"
)

func try(label string, value any) {
	var stderr bytes.Buffer
	s := ffmpeg.Input("clip.mp4").Output("mute.mp4", ffmpeg.KwArgs{"an": value}).
		OverWriteOutput().WithErrorOutput(&stderr)
	err := s.Run()
	fmt.Printf("%s\n  args:   %s\n  result: %v\n", label, strings.Join(s.GetArgs(), " "), err)
	if err != nil {
		lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
		fmt.Printf("  ffmpeg: %s\n", strings.Join(lines[len(lines)-2:], "\n          "))
	}
	fmt.Println()
}

func main() {
	log.SetFlags(0)
	ffmpeg.LogCompiledCommand = false
	try(`"an": true`, true)
	try(`"an": ""`, "")
}
