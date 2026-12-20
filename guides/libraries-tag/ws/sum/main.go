package main

import (
	"bytes"
	"crypto/sha1"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dhowden/tag"
)

func main() {
	dir := os.Args[1]
	fmt.Printf("%-30s %-14s %s\n", "", "tag.Sum", "SHA-1 of the audio after the tag")
	for _, name := range []string{
		"with_tags/sample.id3v23.mp3",
		"with_tags/sample.id3v24.mp3",
		"with_tags/sample.flac",
		"without_tags/sample.flac",
		"with_tags/sample.ogg",
		"without_tags/sample.ogg",
	} {
		file, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			panic(err)
		}
		sum, err := tag.Sum(bytes.NewReader(file))
		if err != nil {
			panic(err)
		}
		fmt.Printf("%-30s %-14s %s\n", name, sum[:12], audio(file))
	}
}

// audio hashes the bytes that follow the tag. It only knows ID3v2 and FLAC,
// the two formats this program looks at.
func audio(file []byte) string {
	switch {
	case bytes.HasPrefix(file, []byte("ID3")):
		size := int(file[6])<<21 | int(file[7])<<14 | int(file[8])<<7 | int(file[9])
		return hash(file[10+size:])
	case bytes.HasPrefix(file, []byte("fLaC")):
		// Skip the metadata blocks: a header byte, a 3-byte length, the block.
		pos := 4
		for {
			last, length := file[pos]&0x80 != 0, int(file[pos+1])<<16|int(file[pos+2])<<8|int(file[pos+3])
			pos += 4 + length
			if last {
				return hash(file[pos:])
			}
		}
	}
	return "(not worked out for this format)"
}

func hash(b []byte) string {
	return fmt.Sprintf("%x", sha1.Sum(b))[:12]
}
