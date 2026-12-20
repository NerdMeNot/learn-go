package conf

import (
	"os"
	"strings"
	"testing"
)

func TestPortUnset(t *testing.T) {
	t.Setenv("PORT", "") // registers the restore first...
	os.Unsetenv("PORT")  // ...so unsetting here is undone too
	if got, err := Port(); err != nil || got != 8080 {
		t.Errorf("Port() with PORT unset = %d, %v; want 8080", got, err)
	}
}

func TestPort(t *testing.T) {
	cases := []struct {
		env  string
		want int
	}{
		{"", 8080},
		{"3000", 3000},
		{"1", 1},
		{"65535", 65535},
	}
	for _, c := range cases {
		t.Run("PORT="+c.env, func(t *testing.T) {
			t.Setenv("PORT", c.env)
			if got, err := Port(); err != nil || got != c.want {
				t.Errorf("Port() = %d, %v; want %d", got, err, c.want)
			}
		})
	}
}

func TestPortErrors(t *testing.T) {
	for _, env := range []string{"http", "0", "65536", "-1", "80.5", " 80"} {
		t.Run("PORT="+env, func(t *testing.T) {
			t.Setenv("PORT", env)
			_, err := Port()
			if err == nil || !strings.Contains(err.Error(), env) {
				t.Errorf("Port() error = %v, want one that names %q", err, env)
			}
		})
	}
}
