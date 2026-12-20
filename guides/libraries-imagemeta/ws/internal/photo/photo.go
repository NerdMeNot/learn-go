// Package photo builds a tiny JPEG with EXIF tags we choose, so the programs
// on the page have a photo whose contents we know before the library reads it.
package photo

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/jpeg"
	"math"
)

// Tags is what goes into the photo. Zero values are left out of the file.
type Tags struct {
	Make, Model string
	Taken       string  // "2026:07:04 09:00:00", EXIF's own format, no time zone
	Offset      string  // "+01:00": the time zone, if the camera knows it
	Orientation uint16  // 1 to 8
	Lat, Lon    float64 // signed decimal degrees
	HasGPS      bool
}

type entry struct {
	tag, typ uint16
	count    uint32
	data     []byte
}

func ascii(tag uint16, s string) entry {
	b := append([]byte(s), 0)
	return entry{tag, 2, uint32(len(b)), b}
}

func short(tag, v uint16) entry {
	return entry{tag, 3, 1, binary.LittleEndian.AppendUint16(nil, v)}
}

func long(tag uint16, v uint32) entry {
	return entry{tag, 4, 1, binary.LittleEndian.AppendUint32(nil, v)}
}

func version(tag uint16, v [4]byte) entry {
	return entry{tag, 1, 4, v[:]}
}

// dms turns decimal degrees into three rationals: degrees, minutes, seconds.
func dms(tag uint16, deg float64) entry {
	deg = math.Abs(deg)
	d := math.Floor(deg)
	m := math.Floor((deg - d) * 60)
	s := ((deg-d)*60 - m) * 60
	var b []byte
	for _, r := range [][2]uint32{{uint32(d), 1}, {uint32(m), 1}, {uint32(math.Round(s * 10000)), 10000}} {
		b = binary.LittleEndian.AppendUint32(b, r[0])
		b = binary.LittleEndian.AppendUint32(b, r[1])
	}
	return entry{tag, 5, 3, b}
}

// encode writes one IFD that starts at offset start, followed by its long values.
func encode(start uint32, es []entry) []byte {
	out := binary.LittleEndian.AppendUint16(nil, uint16(len(es)))
	next := start + 2 + 12*uint32(len(es)) + 4
	var extra []byte
	for _, e := range es {
		out = binary.LittleEndian.AppendUint16(out, e.tag)
		out = binary.LittleEndian.AppendUint16(out, e.typ)
		out = binary.LittleEndian.AppendUint32(out, e.count)
		if len(e.data) <= 4 {
			out = append(out, e.data...)
			out = append(out, make([]byte, 4-len(e.data))...)
			continue
		}
		out = binary.LittleEndian.AppendUint32(out, next+uint32(len(extra)))
		extra = append(extra, e.data...)
		if len(extra)%2 == 1 {
			extra = append(extra, 0)
		}
	}
	out = append(out, 0, 0, 0, 0) // no next IFD
	return append(out, extra...)
}

func ref(neg bool, plus, minus string) string {
	if neg {
		return minus
	}
	return plus
}

// JPEG returns a small grey JPEG with the EXIF tags in t.
func JPEG(t Tags) []byte {
	var ifd0, exifIFD, gps []entry
	if t.Make != "" {
		ifd0 = append(ifd0, ascii(0x010f, t.Make))
	}
	if t.Model != "" {
		ifd0 = append(ifd0, ascii(0x0110, t.Model))
	}
	if t.Orientation != 0 {
		ifd0 = append(ifd0, short(0x0112, t.Orientation))
	}
	if t.Taken != "" {
		exifIFD = append(exifIFD, ascii(0x9003, t.Taken))
	}
	if t.Offset != "" {
		exifIFD = append(exifIFD, ascii(0x9011, t.Offset))
	}
	if t.HasGPS {
		gps = append(gps,
			version(0x0000, [4]byte{2, 3, 0, 0}),
			ascii(0x0001, ref(t.Lat < 0, "N", "S")), dms(0x0002, t.Lat),
			ascii(0x0003, ref(t.Lon < 0, "E", "W")), dms(0x0004, t.Lon))
	}
	// The pointers' values do not change the sizes, so lay out once with zeros, then again.
	var tiff []byte
	var exifAt, gpsAt uint32
	for pass := 0; pass < 2; pass++ {
		es := append([]entry{}, ifd0...)
		if len(exifIFD) > 0 {
			es = append(es, long(0x8769, exifAt))
		}
		if len(gps) > 0 {
			es = append(es, long(0x8825, gpsAt))
		}
		tiff = append([]byte("II*\x00"), binary.LittleEndian.AppendUint32(nil, 8)...)
		tiff = append(tiff, encode(8, es)...)
		if len(exifIFD) > 0 {
			exifAt = uint32(len(tiff))
			tiff = append(tiff, encode(exifAt, exifIFD)...)
		}
		if len(gps) > 0 {
			gpsAt = uint32(len(tiff))
			tiff = append(tiff, encode(gpsAt, gps)...)
		}
	}
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, image.NewGray(image.Rect(0, 0, 16, 8)), nil); err != nil {
		panic(err)
	}
	app1 := append([]byte("Exif\x00\x00"), tiff...)
	out := []byte{0xff, 0xd8, 0xff, 0xe1}
	out = binary.BigEndian.AppendUint16(out, uint16(len(app1)+2))
	out = append(out, app1...)
	return append(out, jpg.Bytes()[2:]...)
}
