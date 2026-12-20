package safe

// SafeDivide returns a / b. Integer division by zero panics in Go; SafeDivide
// recovers from that panic and returns it as an error instead, with q = 0.
// Do not check b yourself: the point is to use defer and recover.
func SafeDivide(a, b int) (q int, err error) {
	panic("TODO: defer a func that calls recover() and sets err; then return a / b, nil")
}
