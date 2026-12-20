package header

import (
	"strings"
	"testing"
	"testing/iotest"
)

func TestMagic(t *testing.T) {
	// strings.Reader hands over as much as asked for, so this passes.
	if err := Magic(strings.NewReader("GOPK and the rest")); err != nil {
		t.Errorf("strings.Reader: %v", err)
	}
	// A network connection or a pipe may return fewer bytes. iotest.OneByteReader returns
	// one byte per Read, and finds the bug.
	if err := Magic(iotest.OneByteReader(strings.NewReader("GOPK and the rest"))); err != nil {
		t.Errorf("OneByteReader: %v", err)
	}
}
