// testify: assert (the test goes on), require (the test stops) and suite.
package orders_test

import (
	"context"
	"errors"
	"testing"

	"example.com/orders"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

func TestParse(t *testing.T) {
	got, err := orders.Parse("B2 fig:3:20 #gift #rush")
	require.NoError(t, err) // stop here if Parse failed: got is not worth checking
	assert.Equal(t, "B2", got.ID)
	assert.Equal(t, []orders.Line{{"fig", 3, 20}}, got.Lines)
	assert.ElementsMatch(t, []string{"rush", "gift"}, got.Tags) // any order
	assert.Equal(t, 60, got.Total())
}

func TestParseBadLine(t *testing.T) {
	_, err := orders.Parse("C3 apple:two:50")
	assert.ErrorIs(t, err, orders.ErrBadLine)
	assert.ErrorContains(t, err, `"apple:two:50"`)
}

// A suite: a struct whose methods are the tests, with set-up run before each.
type placeSuite struct {
	suite.Suite
	store *fakeStore
}

func (s *placeSuite) SetupTest() { s.store = &fakeStore{} }

func (s *placeSuite) TestSaves() {
	total, err := orders.Place(context.Background(), s.store, "A1 apple:2:50 pear:1:75")
	s.Require().NoError(err)
	s.Equal(175, total)
	s.Len(s.store.saved, 1)
}

func (s *placeSuite) TestStoreDown() {
	s.store.err = errors.New("connection refused")
	_, err := orders.Place(context.Background(), s.store, "A1 apple:2:50")
	s.ErrorIs(err, s.store.err)
}

func TestPlace(t *testing.T) { suite.Run(t, new(placeSuite)) }

type fakeStore struct {
	saved []orders.Order
	err   error
}

func (f *fakeStore) Save(_ context.Context, o orders.Order) error {
	if f.err != nil {
		return f.err
	}
	f.saved = append(f.saved, o)
	return nil
}
