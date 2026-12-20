package top

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestMain runs the tests, then does what a second terminal command would:
// go tool pprof -top on the profile that -cpuprofile or -memprofile asked for.
// (Profiles are written when m.Run returns.) This page runs one command per program.
func TestMain(m *testing.M) {
	code := m.Run()
	if p := flag.Lookup("test.cpuprofile").Value.String(); p != "" {
		pprof("-top", "-nodecount=12", p)
	}
	if p := flag.Lookup("test.memprofile").Value.String(); p != "" {
		pprof("-top", "-nodecount=8", "-sample_index=alloc_space", p)
	}
	os.Exit(code)
}

func pprof(args ...string) {
	fmt.Println("$ go tool pprof", strings.Join(args, " "))
	cmd := exec.Command("go", append([]string{"tool", "pprof"}, args...)...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		panic(err)
	}
}
