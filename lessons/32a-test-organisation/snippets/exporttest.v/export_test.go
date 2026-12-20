package shop

// Discount gives this package's tests the unexported discount. The file ends in _test.go,
// so it is compiled only by go test: the package's users never see Discount.
var Discount = discount
