package main

import (
	"context"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

// TestMain makes the test binary double as the k command inside scripts:
// when a script runs `exec k ...`, it re-runs this binary as k.
func TestMain(m *testing.M) {
	os.Exit(testscript.RunMain(m, map[string]func() int{
		"k": func() int {
			return run(context.Background(), os.Args[1:], env{os.Stdin, os.Stdout, os.Stderr, os.Getenv})
		},
	}))
}

func TestScripts(t *testing.T) {
	testscript.Run(t, testscript.Params{
		Dir: "testdata/script",
		Setup: func(e *testscript.Env) error {
			srv := httptest.NewTLSServer(fakeAPI())
			e.Defer(srv.Close)
			path, err := kubeconfigFor(e.WorkDir, srv)
			e.Setenv("KUBECONFIG", path)
			return err
		},
	})
}
