package squares

// Squares returns the square of every number, computing each one in its own
// goroutine. The result is in the same order as nums, and has the same length.
// It must not race: run the tests with `go test -race`.
func Squares(nums []int) []int {
	panic("TODO: make the result slice first, start one goroutine per index that writes only out[i], and wait for them all")
}
