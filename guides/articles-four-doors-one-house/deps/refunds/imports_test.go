package refunds_test

import (
	"os/exec"
	"strings"
	"testing"
)

// The rules must not depend on any way in, or on any place to keep things.
func TestRulesImportNoAdapter(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	banned := []string{
		"net/http",
		"database/sql",
		"google.golang.org/grpc",
		"github.com/twmb/franz-go",
		"modernc.org/sqlite",
		"shop/store",
		"shop/cmd",
	}
	for _, pkg := range strings.Fields(string(out)) {
		for _, no := range banned {
			if pkg == no || strings.HasPrefix(pkg, no+"/") {
				t.Errorf("package refunds depends on %s", pkg)
			}
		}
	}
}
