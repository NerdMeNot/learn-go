// matryer/is: four checks (Equal, True, NoErr, Fail), and the comment at the end of a
// line is the failure message.
package orders_test

import (
	"errors"
	"testing"

	"example.com/orders"
	"github.com/matryer/is"
)

func TestParse(t *testing.T) {
	is := is.New(t)
	got, err := orders.Parse("B2 fig:3:20 #gift #rush")
	is.NoErr(err)                                      // Parse
	is.Equal(got.ID, "B2")                             // the id
	is.Equal(got.Lines, []orders.Line{{"fig", 3, 20}}) // the lines
	is.Equal(got.Tags, []string{"gift", "rush"})       // the tags
	is.Equal(got.Total(), 60)                          // the total
}

func TestParseBadLine(t *testing.T) {
	is := is.New(t)
	_, err := orders.Parse("C3 apple:two:50")
	is.True(errors.Is(err, orders.ErrBadLine)) // wraps ErrBadLine
}
