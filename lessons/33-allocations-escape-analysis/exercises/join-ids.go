package ids

// JoinIDs returns the ids in decimal, separated by commas: "1001,1002,1003".
// It must make at most one allocation, the string it returns.
func JoinIDs(ids []int) string {
	panic("TODO: append each id with strconv.AppendInt into one []byte, then convert once")
}
