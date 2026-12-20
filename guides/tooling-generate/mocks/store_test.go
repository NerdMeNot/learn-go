package mocks

import (
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestGreeting(t *testing.T) {
	ctrl := gomock.NewController(t)
	s := NewMockStore(ctrl)
	s.EXPECT().Name(1).Return("Ada", nil)
	s.EXPECT().Name(2).Return("", errors.New("no such user"))

	if got := Greeting(s, 1); got != "Hello, Ada" {
		t.Errorf("Greeting(1) = %q", got)
	}
	if got := Greeting(s, 2); got != "Hello, stranger" {
		t.Errorf("Greeting(2) = %q", got)
	}
}
