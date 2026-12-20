package key

import "strconv"

// AppendKey appends "<prefix>:<id>" to dst and returns the extended slice, like the
// strconv.Append functions. When dst has room, it must not allocate.
func AppendKey(dst []byte, prefix string, id int) []byte {
	dst = append(dst, prefix...)
	dst = append(dst, ':')
	return strconv.AppendInt(dst, int64(id), 10)
}
