package key

// AppendKey appends "<prefix>:<id>" to dst and returns the extended slice, like the
// strconv.Append functions. When dst has room, it must not allocate.
func AppendKey(dst []byte, prefix string, id int) []byte {
	panic("TODO: append the prefix, a colon, then strconv.AppendInt")
}
