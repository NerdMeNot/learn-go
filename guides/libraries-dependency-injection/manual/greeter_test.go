package main

import "testing"

// fakeUsers stands in for the store: the greeter takes an interface, so a test passes this.
type fakeUsers map[int]string

func (f fakeUsers) Name(id int) (string, error) {
	if n, ok := f[id]; ok {
		return n, nil
	}
	return "", ErrNoUser
}

func TestGreet(t *testing.T) {
	g := NewGreeter(Config{Greeting: "Hi"}, fakeUsers{3: "Linus"})
	got, err := g.Greet(3)
	if err != nil || got != "Hi, Linus!" {
		t.Fatalf("Greet(3) = %q, %v", got, err)
	}
	if _, err := g.Greet(4); err != ErrNoUser {
		t.Fatalf("Greet(4) err = %v, want ErrNoUser", err)
	}
}
