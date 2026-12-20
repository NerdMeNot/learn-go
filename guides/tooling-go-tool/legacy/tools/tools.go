//go:build tools

// Package tools records the tools this module uses, the way modules did before Go 1.24:
// a blank import keeps golang.org/x/tools in go.mod, and the build tag keeps this file
// out of every build.
package tools

import _ "golang.org/x/tools/cmd/stringer"
