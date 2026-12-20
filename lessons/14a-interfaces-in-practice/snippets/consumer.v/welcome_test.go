package welcome

import (
	"errors"
	"testing"

	"example/store"
)

// fakeUsers is a test double: a map with the one method Message needs.
// No mocking library, no generated code.
type fakeUsers map[int]string

func (f fakeUsers) User(id int) (string, error) {
	if name, ok := f[id]; ok {
		return name, nil
	}
	return "", errors.New("no such user")
}

func TestMessage(t *testing.T) {
	got, err := Message(fakeUsers{7: "Zoë"}, 7)
	if err != nil || got != "Welcome back, Zoë!" {
		t.Fatalf("Message = %q, %v", got, err)
	}
}

func TestMessageUnknownUser(t *testing.T) {
	_, err := Message(fakeUsers{}, 7)
	if err == nil || err.Error() != "welcome: no such user" {
		t.Fatalf("err = %v", err)
	}
}

// The real *store.DB fits the same interface, without naming it.
func TestWithTheRealStore(t *testing.T) {
	db := store.Open()
	defer db.Close()
	got, err := Message(db, 2)
	if err != nil || got != "Welcome back, Bo!" {
		t.Fatalf("Message = %q, %v", got, err)
	}
}
