package example

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestWrongProfile profiles the app on a test setup that uses the other hasher, then builds
// with that profile and prints what the compiler devirtualised. Production runs FNV.
func TestWrongProfile(t *testing.T) {
	os.Remove("app/default.pgo")
	run(t, "go", "build", "-o", "app.bin", "./app")
	run(t, "./app.bin", "-hash=bytes", "-cpuprofile=app/default.pgo") // not production's hasher
	for _, line := range run(t, "go", "build", "-gcflags=example/app=-m", "-o", "app.bin", "./app") {
		if strings.Contains(line, "devirtualizing") {
			fmt.Println(line)
		}
	}
}

func run(t *testing.T, name string, args ...string) []string {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n")
}
