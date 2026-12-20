// Command isgen prints, for each Go file named, whether go/ast.IsGenerated says a
// program wrote it: the same test gopls and other tools use.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
)

func main() {
	fset := token.NewFileSet()
	for _, name := range os.Args[1:] {
		f, err := parser.ParseFile(fset, name, nil, parser.ParseComments|parser.PackageClauseOnly)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Printf("%-16s generated=%v\n", name, ast.IsGenerated(f))
	}
}
