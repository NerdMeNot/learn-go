package parallel

import (
	"errors"
	"testing"
)

// db stands in for anything you open and have to close.
type db struct{ closed bool }

func (d *db) Close() { d.closed = true }

func (d *db) Name(id string) (string, error) {
	if d.closed {
		return "", errors.New("database is closed")
	}
	return "user " + id, nil
}

func TestNames(t *testing.T) {
	d := &db{}
	defer d.Close()

	for _, id := range []string{"1", "2"} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			if _, err := d.Name(id); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestNamesFixed(t *testing.T) {
	d := &db{}
	t.Cleanup(d.Close)

	for _, id := range []string{"1", "2"} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			if _, err := d.Name(id); err != nil {
				t.Error(err)
			}
		})
	}
}
