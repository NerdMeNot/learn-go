package checked

import "math"

// Add returns a + b and true, or 0 and false when the true sum does not fit in an int32
// (Go's + would wrap around silently). Add(math.MaxInt32, 1) is 0, false.
func Add(a, b int32) (int32, bool) {
	sum := int64(a) + int64(b)
	if sum < math.MinInt32 || sum > math.MaxInt32 {
		return 0, false
	}
	return int32(sum), true
}
