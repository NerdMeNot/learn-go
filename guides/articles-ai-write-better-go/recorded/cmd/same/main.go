// same takes the function each task asked for out of all six recordings of that task,
// throws away comments and layout, and counts how many different functions are left.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"log"
	"path/filepath"
	"strings"
)

func main() {
	tasks := []struct{ task, file, fn string }{
		{"todo", "todo.go", "MarkDone"},
		{"inventory", "inventory.go", "Restock"},
		{"users", "users.go", "Login"},
		{"average", "inventory.go", "Average"},
		{"names", "names.go", "LoadNames"},
	}
	for _, t := range tasks {
		versions := map[string][]string{}
		var order []string
		dirs, _ := filepath.Glob("recordings/" + t.task + "-*.files")
		for _, dir := range dirs {
			code := function(filepath.Join(dir, t.file), t.fn)
			if _, seen := versions[code]; !seen {
				order = append(order, code)
			}
			id := strings.TrimSuffix(filepath.Base(dir), ".files")
			versions[code] = append(versions[code], strings.TrimPrefix(id, t.task+"-"))
		}
		fmt.Printf("%s: %d sessions, %d different\n", t.fn, len(dirs), len(versions))
		for _, code := range order {
			fmt.Printf("    %s\n", strings.Join(versions[code], "  "))
		}
	}
}

// function returns the source of one function, without its comments.
func function(path, name string) string {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0) // 0: don't keep comments
	if err != nil {
		log.Fatal(err)
	}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == name {
			var b bytes.Buffer
			printer.Fprint(&b, token.NewFileSet(), fn)
			return b.String()
		}
	}
	log.Fatalf("no %s in %s", name, path)
	return ""
}
