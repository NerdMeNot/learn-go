package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"os"
)

// Every box starts with a 4-byte size and a 4-byte type. This lists the
// top-level ones and ignores the rare 64-bit sizes.
func main() {
	data, err := os.ReadFile("data/prog_8s.mp4")
	if err != nil {
		log.Fatal(err)
	}
	for pos := 0; pos+8 <= len(data); {
		size := int(binary.BigEndian.Uint32(data[pos:]))
		fmt.Printf("%-4s %6d bytes\n", data[pos+4:pos+8], size)
		if size < 8 {
			break
		}
		pos += size
	}
}
