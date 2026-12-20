package main

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/dhowden/tag"
)

func main() {
	fmt.Printf("%-20s %-9s %s\n", "date written", "ID3v2.4", "FLAC")
	for _, date := range []string{
		"2024",
		"2024-04-17",
		"2024-04",
		"2024-04-17T10:30",
		"17-04-2024",
	} {
		fmt.Printf("%-20s %-9d %d\n", date, year(id3v24(date)), year(flac(date)))
	}
}

func year(file []byte) int {
	m, err := tag.ReadFrom(bytes.NewReader(file))
	if err != nil {
		panic(err)
	}
	return m.Year()
}

// id3v24 is a tiny ID3v2.4 tag with one frame, TDRC (the recording time).
func id3v24(date string) []byte {
	body := append([]byte{3}, date...) // 3 means the text is UTF-8
	size := len(body)

	var b bytes.Buffer
	b.WriteString("ID3\x04\x00\x00")
	b.Write(syncsafe(10 + size))
	b.WriteString("TDRC")
	b.Write(syncsafe(size))
	b.Write([]byte{0, 0})
	b.Write(body)
	return b.Bytes()
}

func syncsafe(n int) []byte {
	return []byte{byte(n >> 21 & 0x7f), byte(n >> 14 & 0x7f), byte(n >> 7 & 0x7f), byte(n & 0x7f)}
}

// flac is a FLAC file that is only a Vorbis comment block with DATE=<date>.
func flac(date string) []byte {
	var comment bytes.Buffer
	binary.Write(&comment, binary.LittleEndian, uint32(0)) // no vendor string
	binary.Write(&comment, binary.LittleEndian, uint32(1)) // one comment
	field := "DATE=" + date
	binary.Write(&comment, binary.LittleEndian, uint32(len(field)))
	comment.WriteString(field)

	var b bytes.Buffer
	b.WriteString("fLaC")
	b.WriteByte(0x80 | 4) // last block, type 4 = Vorbis comment
	b.Write([]byte{0, 0, byte(comment.Len())})
	b.Write(comment.Bytes())
	return b.Bytes()
}
