package ids

import "strconv"

// JoinIDs returns the ids in decimal, separated by commas: "1001,1002,1003".
// It must make at most one allocation, the string it returns.
func JoinIDs(ids []int) string {
	if len(ids) == 0 {
		return ""
	}
	var stack [256]byte // room for most lists; append moves to the heap if not
	buf := stack[:0]
	for i, id := range ids {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = strconv.AppendInt(buf, int64(id), 10)
	}
	return string(buf) // the one allocation
}
