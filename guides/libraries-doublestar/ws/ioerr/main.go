// A folder the program is not allowed to read. Stand-in: the permission error is
// made by a wrapper around an in-memory filesystem, because the runner is root and
// root can read everything.
package main

import (
	"fmt"
	"io/fs"
	"testing/fstest"

	"github.com/bmatcuk/doublestar/v4"
)

// locked behaves like an fstest.MapFS where reading the folder "payroll" fails
// with a permission error.
type locked struct{ fstest.MapFS }

func (l locked) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == "payroll" {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
	}
	return l.MapFS.ReadDir(name)
}

func main() {
	fsys := locked{fstest.MapFS{
		"reports/q1.csv": {Data: []byte("1")},
		"reports/q2.csv": {Data: []byte("2")},
		"payroll/q1.csv": {Data: []byte("3")},
		"payroll/q2.csv": {Data: []byte("4")},
	}}

	m, err := doublestar.Glob(fsys, "*/*.csv")
	fmt.Println("default:           ", len(m), "files", m, "error:", err)

	m, err = doublestar.Glob(fsys, "*/*.csv", doublestar.WithFailOnIOErrors())
	fmt.Println("WithFailOnIOErrors:", len(m), "files", m, "error:", err)
}
