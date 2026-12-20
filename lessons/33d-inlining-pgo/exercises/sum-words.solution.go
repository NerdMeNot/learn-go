package wire

// SumWords adds up b read as 4-byte words, lowest byte first (little-endian), and ignores
// up to 3 bytes left over at the end. Read four bytes at a time with one bounds check each:
// a hint like _ = b[3], or binary.LittleEndian.Uint32, which has one.
func SumWords(b []byte) uint32 {
	var sum uint32
	for len(b) >= 4 {
		_ = b[3]
		sum += uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
		b = b[4:]
	}
	return sum
}
