package example

import (
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

// TestSpeed builds the app with and without a profile of its own workload. Then it runs, five
// times in turn, the plain binary, the PGO binary and the plain binary again, and compares the
// CPU time (user time) of the fastest run of each. Plain against plain shows the noise.
func TestSpeed(t *testing.T) {
	os.Remove("app/default.pgo")
	run(t, "go", "build", "-pgo=off", "-o", "plain.bin", "./app")
	run(t, "./plain.bin", "-cpuprofile=app/default.pgo")
	run(t, "go", "build", "-o", "pgo.bin", "./app") // -pgo=auto: uses app/default.pgo

	best := make([]time.Duration, 3)
	for range 5 {
		for i, bin := range []string{"./plain.bin", "./pgo.bin", "./plain.bin"} {
			if d := run(t, bin, "-rounds=4000"); best[i] == 0 || d < best[i] {
				best[i] = d
			}
		}
	}
	fmt.Printf("plain build, second set of runs against the first: %.2f\n", float64(best[2])/float64(best[0]))
	fmt.Printf("PGO build against the plain build's first set:      %.2f\n", float64(best[1])/float64(best[0]))
}

// run runs a command and returns the CPU time it used.
func run(t *testing.T, name string, args ...string) time.Duration {
	cmd := exec.Command(name, args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return cmd.ProcessState.UserTime()
}
