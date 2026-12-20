package wire

// SumWords adds up b read as 4-byte words, lowest byte first (little-endian), and ignores
// up to 3 bytes left over at the end. Read four bytes at a time with one bounds check each:
// a hint like _ = b[3], or binary.LittleEndian.Uint32, which has one.
func SumWords(b []byte) uint32 {
	panic("TODO: loop while len(b) >= 4, add the word at the front, then b = b[4:]")
}
