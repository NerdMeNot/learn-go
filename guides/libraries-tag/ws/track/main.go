package main

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/dhowden/tag"
)

func main() {
	for _, track := range []struct{ number, total int }{{7, 12}, {255, 255}, {256, 256}, {300, 400}} {
		m, err := tag.ReadFrom(bytes.NewReader(m4a("Chapter", track.number, track.total)))
		if err != nil {
			panic(err)
		}
		n, of := m.Track()
		fmt.Printf("written: track %3d of %3d    read back: track %3d of %3d\n", track.number, track.total, n, of)
	}
}

func atom(name string, payload ...[]byte) []byte {
	body := bytes.Join(payload, nil)
	var b bytes.Buffer
	binary.Write(&b, binary.BigEndian, uint32(8+len(body)))
	b.WriteString(name)
	b.Write(body)
	return b.Bytes()
}

// data is an iTunes "data" atom: a class, a locale, then the value.
func data(class byte, value []byte) []byte {
	return atom("data", []byte{0, 0, 0, class, 0, 0, 0, 0}, value)
}

// m4a is only the metadata of an M4A file: a title and a track number.
func m4a(title string, number, total int) []byte {
	trkn := []byte{0, 0, byte(number >> 8), byte(number), byte(total >> 8), byte(total), 0, 0}
	ilst := atom("ilst",
		atom("\xa9nam", data(1, []byte(title))),
		atom("trkn", data(0, trkn)),
	)
	meta := atom("meta", []byte{0, 0, 0, 0}, ilst)
	return bytes.Join([][]byte{
		atom("ftyp", []byte("M4A \x00\x00\x00\x00M4A isom")),
		atom("moov", atom("udta", meta)),
	}, nil)
}
