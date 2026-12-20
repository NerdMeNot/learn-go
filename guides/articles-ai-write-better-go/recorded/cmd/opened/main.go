// opened reads the activity log of every session that had the skill installed, and
// counts how many loaded the skill and how many opened its reference file.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func main() {
	paths, _ := filepath.Glob("recordings/*-with-*.json")
	loaded, opened := 0, 0
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			log.Fatal(err)
		}
		var rec struct {
			Turns []struct {
				Activity struct {
					Skills    []string `json:"skills"`
					FilesRead []string `json:"files_read"`
				} `json:"activity"`
			} `json:"turns"`
		}
		if err := json.Unmarshal(data, &rec); err != nil {
			log.Fatal(err)
		}
		a := rec.Turns[1].Activity
		if slices.Contains(a.Skills, "go-mentor:mentor") {
			loaded++
		}
		if slices.ContainsFunc(a.FilesRead, func(f string) bool { return strings.Contains(f, "/references/") }) {
			opened++
		}
	}
	ref, err := os.ReadFile("skill/values-are-copied.md")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("sessions with the skill installed:  %d\n", len(paths))
	fmt.Printf("sessions that loaded the skill:     %d\n", loaded)
	fmt.Printf("sessions that opened its %d-line reference file: %d\n", bytes.Count(ref, []byte("\n")), opened)
}
