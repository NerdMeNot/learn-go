package size

// ParseSize reads a size such as "512B", "10KB" or "3MB" (1KB = 1024 bytes) and
// returns it in bytes. A missing or unknown unit, or a number that is not a whole
// non-negative number, is an error.
func ParseSize(s string) (int64, error) {
	panic("TODO: find the unit with strings.CutSuffix (try KB and MB before B), then strconv.ParseInt the number")
}
