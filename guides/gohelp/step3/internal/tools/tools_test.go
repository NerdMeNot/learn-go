package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gohelp/internal/agent"
	"gohelp/internal/testutil"
)

// project copies the demo repo, opens the blog as the root, and returns the tools. The diary is NEXT TO the
// blog, outside it: that is the file nobody may read.
func project(t *testing.T) (dir string, root *os.Root, in func(kv ...string) json.RawMessage) {
	t.Helper()
	td := testutil.CopyTestdata(t)
	dir = filepath.Join(td, "blog")
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return dir, root, func(kv ...string) json.RawMessage {
		m := map[string]string{}
		for i := 0; i+1 < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		b, _ := json.Marshal(m)
		return b
	}
}

var ctx = context.Background()

func TestReadFileStaysInsideTheProject(t *testing.T) {
	dir, root, in := project(t)
	r := ReadFile{root}
	if out, err := r.Run(ctx, in("path", "comments.go")); err != nil || !strings.Contains(out, "func Comments") {
		t.Fatalf("out=%q err=%v", out, err)
	}
	if err := os.Symlink("..", filepath.Join(dir, "drafts")); err != nil { // a signpost to the folder above
		t.Fatal(err)
	}
	abs, _ := filepath.Abs(filepath.Join(dir, "..", "diary.txt"))
	for name, path := range map[string]string{
		"dot dot":                  "../diary.txt",
		"a symlink that leads out": "drafts/diary.txt",
		"an absolute path":         abs,
		"dot dot in the middle":    "logs/../../diary.txt",
	} {
		out, err := r.Run(ctx, in("path", path))
		if err == nil || strings.Contains(out, "Kubernetes") {
			t.Errorf("%s: out=%q err=%v, want a refusal", name, out, err)
		}
	}
	// What filepath.IsLocal alone would have said about the symlink path: fine. That is the trap.
	if !isLocal("drafts/diary.txt") {
		t.Error("the lexical check should have passed drafts/diary.txt; the point is that os.Root refused it anyway")
	}
}

func isLocal(p string) bool { return filepath.IsLocal(p) }

func TestReadFileErrors(t *testing.T) {
	_, root, in := project(t)
	r := ReadFile{root}
	for name, input := range map[string]json.RawMessage{
		"no path":       in(),
		"missing":       in("path", "nope.go"),
		"a folder":      in("path", "logs"),
		"wrong type":    json.RawMessage(`{"path": 42}`),
		"not an object": json.RawMessage(`"comments.go"`),
	} {
		if _, err := r.Run(ctx, input); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestListFiles(t *testing.T) {
	dir, root, in := project(t)
	os.WriteFile(filepath.Join(dir, ".hidden"), nil, 0o644)
	out, err := ListFiles{root}.Run(ctx, in())
	if err != nil || out != "comments.go\ncomments_test.go\ngo.mod\nlogs/\n" {
		t.Errorf("out=%q err=%v", out, err)
	}
	if _, err := (ListFiles{root}).Run(ctx, in("path", "..")); err == nil {
		t.Error("listed the folder above the project")
	}
}

func TestEditFile(t *testing.T) {
	dir, root, in := project(t)
	e := EditFile{root}
	edit := in("path", "comments.go", "old_text", `"%d comments"`, "new_text", `"%d comment(s)"`)

	// The person sees a diff before anything is written, and nothing has been written yet.
	preview, err := e.Preview(edit)
	if err != nil || !strings.Contains(preview, "    - ") || !strings.Contains(preview, "    + ") {
		t.Fatalf("preview = %q err=%v", preview, err)
	}
	before, _ := os.ReadFile(filepath.Join(dir, "comments.go"))
	if !strings.Contains(string(before), `"%d comments"`) {
		t.Fatal("Preview changed the file")
	}
	if _, err := e.Run(ctx, edit); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, "comments.go"))
	if !strings.Contains(string(after), `"%d comment(s)"`) {
		t.Errorf("not edited: %s", after)
	}

	for name, input := range map[string]json.RawMessage{
		"the text is not there":   in("path", "comments.go", "old_text", "nothing like this", "new_text", "x"),
		"the text is there twice": in("path", "comments_test.go", "old_text", "comment", "new_text", "x"),
		"outside the project":     in("path", "../diary.txt", "old_text", "Kubernetes", "new_text", "Docker"),
		"no old_text":             in("path", "comments.go", "new_text", "x"),
	} {
		if _, err := e.Preview(input); err == nil {
			t.Errorf("%s: Preview accepted it (the person would be asked about an edit that cannot happen)", name)
		}
		if _, err := e.Run(ctx, input); err == nil {
			t.Errorf("%s: Run accepted it", name)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "..", "diary.txt")); !strings.Contains(string(b), "Kubernetes") {
		t.Error("the diary outside the project was changed")
	}
}

func TestToolsThatChangeThingsAreRisky(t *testing.T) {
	_, root, _ := project(t)
	if _, ok := any(EditFile{root}).(agent.Previewer); !ok {
		t.Error("edit_file must be confirmed")
	}
	if _, ok := any(Run{}).(agent.Previewer); !ok {
		t.Error("run must be confirmed")
	}
	for _, safe := range []any{ReadFile{root}, ListFiles{root}} {
		if _, ok := safe.(agent.Previewer); ok {
			t.Errorf("%T asks for confirmation: reading should not", safe)
		}
	}
	// the schemas are valid JSON and say what is required
	for _, tl := range New(root, ".", RunOptions{}) {
		var s struct {
			Type     string   `json:"type"`
			Required []string `json:"required"`
		}
		if err := json.Unmarshal(tl.Schema(), &s); err != nil || s.Type != "object" {
			t.Errorf("%s: schema %s: %v", tl.Name(), tl.Schema(), err)
		}
	}
}

func TestRun(t *testing.T) {
	dir, _, in := project(t)
	r := Run{Dir: dir, RunOptions: RunOptions{Timeout: 20 * time.Second}}
	out, err := r.Run(ctx, in("command", "go test ./..."))
	if err == nil || !strings.Contains(out, `Comments(1) = "1 comments", want "1 comment"`) {
		t.Errorf("the red test should come back as output and an error: out=%q err=%v", out, err)
	}
	if out, err := r.Run(ctx, in("command", "pwd; echo to stderr >&2")); err != nil || !strings.Contains(out, dir) || !strings.Contains(out, "to stderr") {
		t.Errorf("out=%q err=%v: runs in the project folder, stdout and stderr together", out, err)
	}
	if _, err := r.Preview(in("command", "  ")); err == nil {
		t.Error("an empty command is something to refuse before asking")
	}
}

// The timeout in the article that looked right and left tail and grep running, holding the pipe.
func TestRunKillsTheWholeProcessGroup(t *testing.T) {
	if _, err := os.Stat("/proc/self"); err != nil {
		t.Skip("needs /proc to look for processes")
	}
	dir, _, in := project(t)
	r := Run{Dir: dir, RunOptions: RunOptions{Timeout: 400 * time.Millisecond}}
	start := time.Now()
	out, err := r.Run(ctx, in("command", "sleep 41337 | cat | sleep 41338"))
	if err == nil || !strings.Contains(err.Error(), "killed: it was still running after 400ms") {
		t.Errorf("out=%q err=%v", out, err)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("took %v to come back", d)
	}
	time.Sleep(100 * time.Millisecond)
	if left := processesMatching("sleep 4133"); len(left) > 0 {
		t.Errorf("still running after the timeout: %v", left)
	}
}

func TestRunStopsOnCancel(t *testing.T) {
	dir, _, in := project(t)
	r := Run{Dir: dir, RunOptions: RunOptions{Timeout: time.Minute}}
	c, cancel := context.WithCancel(ctx)
	time.AfterFunc(200*time.Millisecond, cancel)
	start := time.Now()
	_, err := r.Run(c, in("command", "sleep 30"))
	if err == nil || time.Since(start) > 3*time.Second {
		t.Errorf("err=%v after %v", err, time.Since(start))
	}
}

func TestRunKeepsOnlyTheEndsOfHugeOutput(t *testing.T) {
	dir, _, in := project(t)
	r := Run{Dir: dir, RunOptions: RunOptions{Timeout: 20 * time.Second}}
	out, err := r.Run(ctx, in("command", "seq 1 2000000; echo THE-LAST-LINE"))
	if err != nil {
		t.Fatal(err)
	}
	if len(out) > 140<<10 || !strings.HasPrefix(out, "1\n2\n") || !strings.HasSuffix(out, "THE-LAST-LINE\n") || !strings.Contains(out, "bytes of output not kept") {
		t.Errorf("len=%d head=%.20q tail=%.40q", len(out), out, out[max(0, len(out)-40):])
	}
}

func TestRunDoesNotHandTheKeyToTheModel(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "sk-do-not-leak")
	t.Setenv("VOYAGE_API_KEY", "voy-do-not-leak")
	t.Setenv("SOME_SERVICE_TOKEN", "tok-do-not-leak")
	t.Setenv("HARMLESS", "visible")
	dir, _, in := project(t)
	out, err := Run{Dir: dir}.Run(ctx, in("command", "env"))
	if err != nil || strings.Contains(out, "do-not-leak") || !strings.Contains(out, "HARMLESS=visible") {
		t.Errorf("err=%v out has the secret or lost the rest: %q", err, out)
	}
}

func processesMatching(sub string) []string {
	var found []string
	ents, _ := os.ReadDir("/proc")
	for _, e := range ents {
		b, err := os.ReadFile("/proc/" + e.Name() + "/cmdline")
		if err != nil {
			continue
		}
		if cmd := strings.ReplaceAll(string(b), "\x00", " "); strings.Contains(cmd, sub) {
			found = append(found, strings.TrimSpace(cmd))
		}
	}
	return found
}
