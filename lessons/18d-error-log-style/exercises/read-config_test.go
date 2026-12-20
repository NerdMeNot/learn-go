package config

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"unicode"
)

func TestFound(t *testing.T) {
	fsys := fstest.MapFS{"app.json": {Data: []byte(`{"port": 8080}`)}}
	data, err := ReadConfig(fsys, "app.json")
	if err != nil || string(data) != `{"port": 8080}` {
		t.Fatalf("ReadConfig = %q, %v", data, err)
	}
}

func TestMissing(t *testing.T) {
	_, err := ReadConfig(fstest.MapFS{}, "app.json")
	if err == nil {
		t.Fatal("ReadConfig of a missing file returned no error")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("errors.Is(err, fs.ErrNotExist) is false: wrap with %%w (err: %v)", err)
	}
	msg := err.Error()
	if !strings.HasPrefix(msg, "read config: ") {
		t.Errorf("message %q should start with %q", msg, "read config: ")
	}
	if n := strings.Count(msg, "app.json"); n != 1 {
		t.Errorf("message %q names the file %d times, want 1", msg, n)
	}
	if r := []rune(msg)[0]; unicode.IsUpper(r) {
		t.Errorf("message %q starts with a capital letter", msg)
	}
	if strings.HasSuffix(msg, ".") || strings.HasSuffix(msg, "\n") {
		t.Errorf("message %q ends with punctuation", msg)
	}
}
