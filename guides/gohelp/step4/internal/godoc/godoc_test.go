package godoc

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gohelp/internal/mcp"
	"gohelp/internal/testutil"
)

func mustTool(t *testing.T, root string, opt Options) *tool {
	t.Helper()
	d, err := newTool(root, opt)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.root.Close() })
	return d
}

var bg = context.Background()

func TestStandardLibrary(t *testing.T) {
	d := mustTool(t, t.TempDir(), Options{})
	for symbol, want := range map[string]string{
		"strings.Builder.WriteString": "func (b *Builder) WriteString(s string) (int, error)",
		"net/http.Client":             "type Client struct",
		"sort":                        "package sort",
	} {
		out, err := d.Doc(bg, symbol, "")
		if err != nil || !strings.Contains(out, want) {
			t.Errorf("%s: err=%v out=%.200s", symbol, err, out)
		}
	}
}

func TestAPackageOfTheModelsOwnModule(t *testing.T) {
	blog := testutil.CopyBlog(t)
	d := mustTool(t, filepath.Dir(blog), Options{}) // the root is the folder ABOVE the blog; dir says where
	out, err := d.Doc(bg, "blog.Comments", "blog")
	if err != nil || !strings.Contains(out, "func Comments(n int) string") {
		t.Errorf("err=%v out=%q", err, out)
	}
}

func TestLookupFailuresAreErrorsWithAUsefulMessage(t *testing.T) {
	d := mustTool(t, t.TempDir(), Options{})
	_, err := d.Doc(bg, "strings.Builder.WriteAll", "")
	if err == nil || !strings.Contains(err.Error(), "no method or field Builder.WriteAll") {
		t.Errorf("err = %v", err)
	}
	_, err = d.Doc(bg, "nosuchpackage/x", "")
	if err == nil || err.Error() == "" {
		t.Errorf("err = %v", err)
	}
}

func TestSymbolsThatAreNotSymbols(t *testing.T) {
	d := mustTool(t, t.TempDir(), Options{})
	for _, bad := range []string{
		"", "-http=:8080", "--help", "-all", "-src", " strings", "strings ", "strings;ls", "$(id)", "a b",
		"../x", "net/../../etc", "./x", "/etc/passwd", "strings\nfmt", "str\x00ings", strings.Repeat("a", 300),
	} {
		_, err := d.Doc(bg, bad, "")
		if err == nil || !strings.Contains(err.Error(), "is not something go doc can look up") {
			t.Errorf("%q: err = %v", bad, err)
		}
	}
}

func TestDirCannotLeaveTheRoot(t *testing.T) {
	td := testutil.CopyTestdata(t)
	blog := filepath.Join(td, "blog")
	os.Symlink("..", filepath.Join(blog, "up"))
	d := mustTool(t, blog, Options{})
	for name, dir := range map[string]string{
		"dot dot":      "..",
		"deeper":       "logs/../..",
		"absolute":     td,
		"symlink out":  "up",
		"through it":   "up/blog",
		"missing":      "nope",
		"not a folder": "comments.go",
	} {
		out, err := d.Doc(bg, "strings", dir)
		if err == nil || out != "" {
			t.Errorf("%s: dir %q was accepted: out=%.80q", name, dir, out)
		}
	}
	if _, err := d.Doc(bg, "strings", "logs"); err != nil {
		t.Errorf("a folder inside the root: %v", err)
	}
}

func fakeGo(t *testing.T, script string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "go")
	os.WriteFile(p, []byte("#!/bin/sh\n"+script+"\n"), 0o755)
	return p
}

func TestAGoDocThatHangsIsStoppedWithItsHelpers(t *testing.T) {
	d := mustTool(t, t.TempDir(), Options{GoBin: fakeGo(t, `sleep 31337 | cat | sleep 31338`), Timeout: 300 * time.Millisecond})
	start := time.Now()
	_, err := d.Doc(bg, "strings", "")
	if err == nil || !strings.Contains(err.Error(), "took longer than 300ms") || time.Since(start) > 3*time.Second {
		t.Errorf("err=%v after %v", err, time.Since(start))
	}
	time.Sleep(100 * time.Millisecond)
	if _, serr := os.Stat("/proc/self"); serr == nil {
		ents, _ := os.ReadDir("/proc")
		for _, e := range ents {
			if b, err := os.ReadFile("/proc/" + e.Name() + "/cmdline"); err == nil && strings.Contains(string(b), "sleep\x0031337") {
				t.Errorf("helper still running (pid %s)", e.Name())
			}
		}
	}
}

func TestACancelledRequestStopsTheProcess(t *testing.T) {
	d := mustTool(t, t.TempDir(), Options{GoBin: fakeGo(t, `sleep 30`)})
	ctx, cancel := context.WithCancel(bg)
	time.AfterFunc(100*time.Millisecond, cancel)
	start := time.Now()
	_, err := d.Doc(ctx, "strings", "")
	if err == nil || time.Since(start) > 3*time.Second {
		t.Errorf("err=%v after %v", err, time.Since(start))
	}
}

func TestHugeDocumentationKeepsBothEnds(t *testing.T) {
	d := mustTool(t, t.TempDir(), Options{GoBin: fakeGo(t, `echo START; seq 1 100000; echo END`), MaxOut: 2000})
	out, err := d.Doc(bg, "strings", "")
	if err != nil || len(out) > 2200 || !strings.HasPrefix(out, "START") || !strings.HasSuffix(out, "END") {
		t.Errorf("err=%v len=%d", err, len(out))
	}
}

func TestStderrIsNotDocumentation(t *testing.T) {
	ok := mustTool(t, t.TempDir(), Options{GoBin: fakeGo(t, `echo "go: downloading something" >&2; echo "the real documentation"`)})
	out, err := ok.Doc(bg, "strings", "")
	if err != nil || out != "the real documentation" {
		t.Errorf("out=%q err=%v: noise from the go command is not part of the answer", out, err)
	}
	bad := mustTool(t, t.TempDir(), Options{GoBin: fakeGo(t, `echo "doc: no symbol X in package strings" >&2; exit 1`)})
	if _, err := bad.Doc(bg, "strings.X", ""); err == nil || err.Error() != "doc: no symbol X in package strings" {
		t.Errorf("err = %v: a failure explains itself with what the command said", err)
	}
}

func TestTheKeyDoesNotReachGoDoc(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "sk-do-not-leak")
	d := mustTool(t, t.TempDir(), Options{GoBin: fakeGo(t, `env`)})
	out, err := d.Doc(bg, "strings", "")
	if err != nil || strings.Contains(out, "do-not-leak") || !strings.Contains(out, "PATH=") {
		t.Errorf("err=%v out=%.200s", err, out)
	}
}

// ---- through the real binary, over a real pipe

func TestTheServerBinary(t *testing.T) {
	bin := testutil.BuildBinary(t, "godoc-mcp")
	var logs strings.Builder
	c, err := mcp.Start(bg, mcp.Command{Path: bin, Args: []string{"-root", t.TempDir()}, Log: &logs})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	tools, err := c.ListTools(bg)
	if err != nil || len(tools) != 1 || tools[0].Name != "go_doc" || !tools[0].ReadOnly() {
		t.Fatalf("tools=%+v err=%v", tools, err)
	}
	if !strings.Contains(string(tools[0].InputSchema), `"additionalProperties":false`) && !strings.Contains(string(tools[0].InputSchema), `"additionalProperties": false`) {
		t.Errorf("schema: %s", tools[0].InputSchema)
	}
	res, err := c.CallTool(bg, "go_doc", json.RawMessage(`{"symbol":"strings.NewReplacer"}`))
	if err != nil || res.IsError || !strings.Contains(res.Text(), "func NewReplacer(oldnew ...string) *Replacer") {
		t.Errorf("res=%+v err=%v", res, err)
	}
	// Failures are results, not protocol errors, and none of this is wasted on the connection.
	for args, want := range map[string]string{
		`{"symbol":"-all"}`:               "is not something go doc can look up",
		`{"symbol":"strings","dir":".."}`: "must be a folder inside the allowed root",
		`{"symbol":"strings.Nope"}`:       "no symbol Nope",
		`{}`:                              `missing required argument "symbol"`,
		`{"symbol":"strings","extra":1}`:  `unexpected argument "extra"`,
	} {
		res, err := c.CallTool(bg, "go_doc", json.RawMessage(args))
		if err != nil || !res.IsError || !strings.Contains(res.Text(), want) {
			t.Errorf("%s: res=%+v err=%v", args, res, err)
		}
	}
}

// stdout is the protocol. Whatever else the program prints must not end up there.
func TestNothingButProtocolOnStdout(t *testing.T) {
	bin := testutil.BuildBinary(t, "godoc-mcp")
	cmd := exec.Command(bin, "-root", t.TempDir())
	cmd.Stdin = strings.NewReader(
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}` + "\n" +
			`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n" +
			`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"go_doc","arguments":{"symbol":"strings.Nope"}}}` + "\n" +
			`garbage` + "\n")
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("%d lines on stdout, want 3:\n%s", len(lines), stdout.String())
	}
	for _, l := range lines {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil || m["jsonrpc"] != "2.0" {
			t.Errorf("not a protocol message: %q", l)
		}
	}
}

// What a server written without that care does to its client, so the reader of README can see the failure.
func TestAServerThatPrintsABannerIsUnusable(t *testing.T) {
	_, err := mcp.Start(bg, mcp.Command{Path: "sh", Args: []string{"-c", `echo "godoc server starting on stdio..."; cat`}, Log: os.Stderr})
	if err == nil || !strings.Contains(err.Error(), "not JSON") || !strings.Contains(err.Error(), "godoc server starting") {
		t.Errorf("err = %v", err)
	}
}

func TestCloseKillsAServerThatWillNotLeave(t *testing.T) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(bg, 300*time.Millisecond)
	defer cancel()
	// A server that never answers the handshake and ignores its stdin closing.
	_, err := mcp.Start(ctx, mcp.Command{Path: "sh", Args: []string{"-c", `sleep 31339 & wait`}})
	if err == nil || time.Since(start) > 6*time.Second {
		t.Errorf("err=%v after %v", err, time.Since(start))
	}
	time.Sleep(100 * time.Millisecond)
	if _, serr := os.Stat("/proc/self"); serr == nil {
		ents, _ := os.ReadDir("/proc")
		for _, e := range ents {
			if b, err := os.ReadFile("/proc/" + e.Name() + "/cmdline"); err == nil && strings.Contains(string(b), "sleep\x0031339") {
				t.Errorf("the server's child is still running (pid %s)", e.Name())
			}
		}
	}
}
