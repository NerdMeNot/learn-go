package shapes

import (
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// The test reads shapes.go the way go doc does and checks the first words of
// each comment, as staticcheck's ST1000, ST1020, ST1021 and ST1022 would.
func readDoc(t *testing.T) *doc.Package {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "shapes.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	p, err := doc.NewFromFiles(fset, []*ast.File{f}, "example/shapes")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// startsWith reports whether comment begins with name, allowing an article
// before a type's name ("A Circle is ...").
func startsWith(comment, name string, article bool) bool {
	if article {
		for _, a := range []string{"A ", "An ", "The "} {
			comment = strings.TrimPrefix(comment, a)
		}
	}
	return strings.HasPrefix(comment, name+" ")
}

func TestPackageComment(t *testing.T) {
	if p := readDoc(t); !strings.HasPrefix(p.Doc, "Package shapes ") {
		t.Errorf("package comment starts %q, want \"Package shapes ...\"", firstLine(p.Doc))
	}
}

func TestDeclarationComments(t *testing.T) {
	p := readDoc(t)
	for _, c := range p.Consts {
		if !startsWith(c.Doc, c.Names[0], false) {
			t.Errorf("const %s: comment starts %q", c.Names[0], firstLine(c.Doc))
		}
	}
	for _, typ := range p.Types {
		if !startsWith(typ.Doc, typ.Name, true) {
			t.Errorf("type %s: comment starts %q", typ.Name, firstLine(typ.Doc))
		}
		for _, f := range append(typ.Funcs, typ.Methods...) {
			if !startsWith(f.Doc, f.Name, false) {
				t.Errorf("func %s: comment starts %q", f.Name, firstLine(f.Doc))
			}
		}
	}
}

func TestArea(t *testing.T) {
	if got := NewCircle(2).Area(); got < 12.56 || got > 12.57 {
		t.Errorf("NewCircle(2).Area() = %v, want about 12.566", got)
	}
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
