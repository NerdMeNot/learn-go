package checked

// Add returns a + b and true, or 0 and false when the true sum does not fit in an int32
// (Go's + would wrap around silently). Add(math.MaxInt32, 1) is 0, false.
func Add(a, b int32) (int32, bool) {
	panic("TODO: do the sum in int64, where it cannot overflow, and check it against math.MinInt32 and math.MaxInt32")
}
