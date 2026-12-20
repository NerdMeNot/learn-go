package key

import "testing"

func TestAppendKey(t *testing.T) {
	cases := []struct {
		prefix string
		id     int
		want   string
	}{
		{"user", 42, "user:42"},
		{"user", 0, "user:0"},
		{"order", -7, "order:-7"},
		{"", 1, ":1"},
	}
	for _, c := range cases {
		if got := string(AppendKey(nil, c.prefix, c.id)); got != c.want {
			t.Errorf("AppendKey(nil, %q, %d) = %q, want %q", c.prefix, c.id, got, c.want)
		}
	}
}

func TestAppendKeyKeepsDst(t *testing.T) {
	got := string(AppendKey([]byte("key="), "user", 42))
	if got != "key=user:42" {
		t.Errorf("AppendKey on \"key=\" = %q, want %q", got, "key=user:42")
	}
}

func TestAppendKeyAllocs(t *testing.T) {
	buf := make([]byte, 0, 64)
	n := testing.AllocsPerRun(100, func() {
		buf = AppendKey(buf[:0], "user", 123456)
	})
	if n != 0 {
		t.Errorf("AppendKey allocates %v times per call into a buffer with room, want 0", n)
	}
}
