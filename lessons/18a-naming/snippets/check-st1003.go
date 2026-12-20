// Runs staticcheck's opt-in naming checks (ST1003, ST1016) on a small package and checks
// that the messages the lesson quotes are exactly what staticcheck prints. Not shown.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const src = `package names

type Account struct {
	Id      int
	HomeUrl string
}

func (a *Account) GetId() int { return a.Id }

func (acct *Account) SetHomeUrl(u string) { acct.HomeUrl = u }

const MAX_LEN = 20

func parseHttpUrl(s string) string { return s }

var user_name = parseHttpUrl("x")

func Name() string { return user_name }
`

var want = []string{
	"names.go:4:2: struct field Id should be ID (ST1003)",
	"names.go:5:2: struct field HomeUrl should be HomeURL (ST1003)",
	"names.go:8:19: method GetId should be GetID (ST1003)",
	"names.go:10:22: method SetHomeUrl should be SetHomeURL (ST1003)",
	"names.go:8:19: methods on the same type should have the same receiver name (seen 1x \"a\", 1x \"acct\") (ST1016)",
	"names.go:12:7: should not use ALL_CAPS in Go names; use CamelCase instead (ST1003)",
	"names.go:14:6: func parseHttpUrl should be parseHTTPURL (ST1003)",
	"names.go:16:5: should not use underscores in Go names; var user_name should be userName (ST1003)",
}

func main() {
	dir, err := os.MkdirTemp("", "names")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module names\n\ngo 1.27\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "names.go"), []byte(src), 0o644)

	cmd := exec.Command("staticcheck", "-checks", "ST1003,ST1016", ".")
	cmd.Dir = dir
	out, _ := cmd.CombinedOutput()
	got := string(out)
	ok := true
	for _, w := range want {
		if !strings.Contains(got, w) {
			fmt.Println("missing:", w)
			ok = false
		}
	}
	if !ok {
		fmt.Print(got)
		os.Exit(1)
	}
	fmt.Println("all", len(want), "messages found")

	// And the default checks say nothing about these names.
	cmd = exec.Command("staticcheck", ".")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil || len(out) != 0 {
		fmt.Printf("default checks reported: %s\n", out)
		os.Exit(1)
	}
	fmt.Println("default checks: nothing")
}
