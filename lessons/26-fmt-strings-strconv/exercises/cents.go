package money

// Cents is an amount of money in cents.
type Cents int64

// String formats c as dollars: 1205 is "$12.05", 5 is "$0.05", -50 is
// "-$0.50". Careful: formatting c itself with %v calls String again, so
// format plain int64 values.
func (c Cents) String() string {
	panic("TODO: split into dollars (c / 100) and cents (c % 100), handle the sign, and format with %d and %02d on int64 values")
}
