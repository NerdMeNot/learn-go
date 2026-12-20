// Package testutil finds the demo repo (guides/gohelp/testdata/blog) and copies it, so that tests can
// edit files without touching the original.
package testutil

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestdataDir returns guides/gohelp/testdata, found by walking up from the test's directory.
func TestdataDir(t testing.TB) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		cand := filepath.Join(dir, "testdata", "blog", "go.mod")
		if _, err := os.Stat(cand); err == nil {
			return filepath.Join(dir, "testdata")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("testdata/blog not found above " + dir)
		}
		dir = parent
	}
}

// CopyTestdata copies the whole testdata folder (blog/ and diary.txt) into a temp dir and returns it.
// The diary being next to the blog is the point: it is a file outside the project.
func CopyTestdata(t testing.TB) string {
	t.Helper()
	src, dst := TestdataDir(t), t.TempDir()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

// CopyBlog is CopyTestdata, returning the path of the blog inside the copy.
func CopyBlog(t testing.TB) string { return filepath.Join(CopyTestdata(t), "blog") }

// ScenarioPath is the path of guides/gohelp/scenarios/NAME.json, a fakeclaude scenario shared by every step.
func ScenarioPath(t testing.TB, name string) string {
	t.Helper()
	return filepath.Join(filepath.Dir(TestdataDir(t)), "scenarios", name+".json")
}

// BuildBinary compiles ./cmd/NAME of the step under test into a temporary folder and returns its path.
func BuildBinary(t testing.TB, name string) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for { // walk up from the test's folder to the step's go.mod
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			break
		}
		next := filepath.Dir(dir)
		if next == dir {
			t.Fatal("no go.mod above the test")
		}
		dir = next
	}
	out := filepath.Join(t.TempDir(), name)
	cmd := exec.Command("go", "build", "-o", out, "./cmd/"+name)
	cmd.Dir = dir
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building %s: %v\n%s", name, err, b)
	}
	return out
}

// DocsDir is guides/gohelp/docs: the documentation corpus and the frozen question files.
func DocsDir(t testing.TB) string {
	t.Helper()
	return filepath.Join(TestdataDir(t), "..", "docs")
}
