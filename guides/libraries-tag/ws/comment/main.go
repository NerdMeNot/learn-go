package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"unicode/utf16"

	"github.com/dhowden/tag"
)

func main() {
	// Each case is the COMM (comment) frame of a tiny ID3 tag that also has a title.
	cases := []struct {
		name    string
		version byte
		frame   []byte
	}{
		{"UTF-8, label and text", 3, comm(3, []byte("Ripped by"), []byte("Live at the Roundhouse"), 0)},
		{"UTF-8, no label", 3, comm(3, nil, []byte("Live at the Roundhouse"), 0)},
		{"UTF-16, label Ripped by", 3, comm(1, utf16le("Ripped by"), utf16le("Live"), 0, 0)},
		{"UTF-16, label x then 一", 3, comm(1, utf16le("x一"), utf16le("Live"), 0, 0)},
		{"UTF-16BE, no label", 4, comm(2, nil, utf16be("Live"), 0, 0)},
	}
	for _, c := range cases {
		m, err := tag.ReadFrom(bytes.NewReader(id3(c.version, c.frame)))
		if err != nil {
			fmt.Printf("%-26s error: %v\n", c.name, err)
			continue
		}
		fmt.Printf("%-26s title %q, comment %q\n", c.name, m.Title(), m.Comment())
	}
}

// comm builds a COMM frame body: encoding, language, label, terminator, text.
func comm(encoding byte, label, text []byte, terminator ...byte) []byte {
	body := append([]byte{encoding}, "eng"...)
	body = append(body, label...)
	body = append(body, terminator...)
	return append(body, text...)
}

func utf16le(s string) []byte {
	out := []byte{0xFF, 0xFE} // byte order mark: little-endian
	for _, u := range utf16.Encode([]rune(s)) {
		out = append(out, byte(u), byte(u>>8))
	}
	return out
}

func utf16be(s string) []byte {
	var out []byte
	for _, u := range utf16.Encode([]rune(s)) {
		out = append(out, byte(u>>8), byte(u))
	}
	return out
}

// id3 wraps frames in an ID3v2.3 or ID3v2.4 tag, with a title in front.
func id3(version byte, commFrame []byte) []byte {
	frames := append(frame(version, "TIT2", append([]byte{3}, "Song"...)), frame(version, "COMM", commFrame)...)
	var b bytes.Buffer
	b.WriteString("ID3")
	b.Write([]byte{version, 0, 0})
	b.Write(syncsafe(len(frames)))
	b.Write(frames)
	return b.Bytes()
}

func frame(version byte, id string, body []byte) []byte {
	var b bytes.Buffer
	b.WriteString(id)
	if version == 4 {
		b.Write(syncsafe(len(body)))
	} else {
		binary.Write(&b, binary.BigEndian, uint32(len(body)))
	}
	b.Write([]byte{0, 0})
	b.Write(body)
	return b.Bytes()
}

func syncsafe(n int) []byte {
	return []byte{byte(n >> 21 & 0x7f), byte(n >> 14 & 0x7f), byte(n >> 7 & 0x7f), byte(n & 0x7f)}
}
