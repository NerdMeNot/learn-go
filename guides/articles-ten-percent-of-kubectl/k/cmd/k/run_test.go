package main

import (
	"bytes"
	"context"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// result is what a user would see: two streams and an exit code.
type result struct {
	stdout, stderr string
	code           int
}

func do(ctx context.Context, env map[string]string, args ...string) result {
	var out, errs bytes.Buffer
	code := run(ctx, args, envFor(&out, &errs, env))
	return result{out.String(), errs.String(), code}
}

func envFor(out, errs *bytes.Buffer, vars map[string]string) env {
	return env{
		stdin: strings.NewReader(""), stdout: out, stderr: errs,
		getenv: func(k string) string { return vars[k] },
	}
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("%s differs from %s (go test -update rewrites it)\n--- got\n%s--- want\n%s", name, path, got, want)
	}
}

func TestLs(t *testing.T) {
	cfg := newFakeCluster(t)
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"ls-text", []string{"ls", "--kubeconfig", cfg}},
		{"ls-json", []string{"ls", "--kubeconfig", cfg, "-o", "json"}},
		{"ls-staging", []string{"ls", "--kubeconfig", cfg, "-n", "staging"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := do(context.Background(), nil, tc.args...)
			if r.code != 0 || r.stderr != "" {
				t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
			}
			golden(t, tc.name, r.stdout)
		})
	}
}

func TestExitCodes(t *testing.T) {
	cfg := newFakeCluster(t)
	for _, tc := range []struct {
		args    []string
		code    int
		message string // what the user should be told
	}{
		{[]string{"restart", "api", "--kubeconfig", cfg}, 2, "flag --kubeconfig has to come before the arguments"},
		{[]string{"restart", "--kubeconfig", cfg, "api"}, 0, ""},
		{[]string{"restart", "--kubeconfig", cfg, "nosuch"}, 1, `no deployment called "nosuch"`},
		{[]string{"restart"}, 2, "restart needs <app>"},
		{[]string{"lgos"}, 2, `Did you mean "logs"?`},
		{[]string{"ls", "--timeout", "soon"}, 2, "is not a duration"},
		{[]string{"ls", "--kubeconfig", "/nowhere"}, 1, "reading the kubeconfig /nowhere"},
	} {
		r := do(context.Background(), nil, tc.args...)
		if r.code != tc.code || !strings.Contains(r.stderr, tc.message) {
			t.Errorf("k %s\n  exit %d, stderr %q\n  want exit %d, stderr containing %q",
				strings.Join(tc.args, " "), r.code, r.stderr, tc.code, tc.message)
		}
	}
}

func TestPrecedence(t *testing.T) {
	xdg := t.TempDir()
	os.MkdirAll(filepath.Join(xdg, "k"), 0o755)
	os.WriteFile(filepath.Join(xdg, "k", "config.yaml"), []byte("namespace: from-file\n"), 0o644)

	for _, tc := range []struct {
		name string
		env  map[string]string
		args []string
		want string // the namespace line of `k config`
	}{
		{"default", map[string]string{"HOME": "/h"}, nil, "namespace default default"},
		{"file", map[string]string{"HOME": "/h", "XDG_CONFIG_HOME": xdg}, nil, "namespace from-file config file"},
		{"env", map[string]string{"HOME": "/h", "XDG_CONFIG_HOME": xdg, "K_NAMESPACE": "from-env"}, nil, "namespace from-env environment K_NAMESPACE"},
		{"flag", map[string]string{"HOME": "/h", "XDG_CONFIG_HOME": xdg, "K_NAMESPACE": "from-env"}, []string{"-n", "from-flag"}, "namespace from-flag flag --namespace"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := do(context.Background(), tc.env, append([]string{"config"}, tc.args...)...)
			var got string
			for _, line := range strings.Split(r.stdout, "\n") {
				if strings.HasPrefix(line, "namespace") {
					got = strings.Join(strings.Fields(line), " ")
				}
			}
			if got != tc.want {
				t.Errorf("namespace line is %q, want %q", got, tc.want)
			}
		})
	}
}

// Results go to stdout and chatter goes to stderr, so that `k logs -f api | grep error` works.
func TestFollowKeepsStdoutForResults(t *testing.T) {
	cfg := newFakeCluster(t)
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(500*time.Millisecond, cancel) // the user presses Ctrl-C
	r := do(ctx, nil, "logs", "-f", "--kubeconfig", cfg, "api")

	if r.code != 130 {
		t.Errorf("exit %d, want 130 after Ctrl-C", r.code)
	}
	for _, line := range strings.Split(strings.TrimSpace(r.stdout), "\n") {
		if !strings.Contains(line, " | ") {
			t.Errorf("stdout has a line that isn't a log line: %q", line)
		}
	}
	if !strings.Contains(r.stderr, "following api-7598f8cf97-bw9jt") {
		t.Errorf("stderr should say which pod we're following, got %q", r.stderr)
	}
}

func TestTimeoutCoversTheWholeCommand(t *testing.T) {
	cfg := newFakeCluster(t)
	r := do(context.Background(), nil, "ls", "--kubeconfig", cfg, "--timeout", "1ns")
	if r.code != 1 || !strings.Contains(r.stderr, "timed out after 1ns") {
		t.Errorf("exit %d, stderr %q", r.code, r.stderr)
	}
}
