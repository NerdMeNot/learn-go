package allocs

import (
	"fmt"
	"strconv"
)

// KeySprintf builds a cache key such as "user:42" with fmt.Sprintf.
func KeySprintf(id int) string {
	return fmt.Sprintf("user:%d", id)
}

// KeyAppend builds the same key into a buffer the caller owns.
func KeyAppend(buf []byte, id int) []byte {
	buf = append(buf, "user:"...)
	return strconv.AppendInt(buf, int64(id), 10)
}
