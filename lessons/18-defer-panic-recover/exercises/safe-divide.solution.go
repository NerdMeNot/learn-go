package safe

import "fmt"

// SafeDivide returns a / b. Integer division by zero panics in Go; SafeDivide
// recovers from that panic and returns it as an error instead, with q = 0.
// Do not check b yourself: the point is to use defer and recover.
func SafeDivide(a, b int) (q int, err error) {
	defer func() {
		if r := recover(); r != nil {
			q = 0
			err = fmt.Errorf("safe divide %d / %d: %v", a, b, r)
		}
	}()
	return a / b, nil
}
