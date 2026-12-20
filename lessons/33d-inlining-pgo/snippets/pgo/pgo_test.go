package example

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// TestPGO runs the steps of a PGO build, as you would type them:
//
//	go build -o app.bin ./app                         a build with no profile
//	./app.bin -cpuprofile=app/default.pgo             the real workload, profiled
//	go build -pgo=off -gcflags=example/app=-m ./app   what the compiler did without it
//	go build -gcflags=example/app=-m ./app            and with it (-pgo=auto finds default.pgo)
//
// and prints the compiler's report lines that only one of the two builds has.
func TestPGO(t *testing.T) {
	os.Remove("app/default.pgo") // start with no profile
	run(t, "go", "build", "-o", "app.bin", "./app")
	run(t, "./app.bin", "-cpuprofile=app/default.pgo")
	without := run(t, "go", "build", "-pgo=off", "-gcflags=example/app=-m", "-o", "app.bin", "./app")
	with := run(t, "go", "build", "-gcflags=example/app=-m", "-o", "app.bin", "./app")
	fmt.Println("only in the build with default.pgo:\n" + onlyIn(with, without))
	fmt.Println("only in the build without it:\n" + onlyIn(without, with))
}

func run(t *testing.T, name string, args ...string) []string {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n")
}

func onlyIn(a, b []string) string {
	var lines []string
	for _, line := range a {
		if strings.HasPrefix(line, "app/") && !slices.Contains(b, line) {
			lines = append(lines, "    "+line)
		}
	}
	return strings.Join(lines, "\n")
}
