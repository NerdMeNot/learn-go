// Command server is Gotenberg with only two of its modules: the HTTP API and
// the PDF routes. The Chromium and LibreOffice modules are left out.
package main

import (
	gotenbergcmd "github.com/gotenberg/gotenberg/v9/cmd"
	_ "github.com/gotenberg/gotenberg/v9/pkg/modules/api"
	_ "github.com/gotenberg/gotenberg/v9/pkg/modules/pdf"
)

func main() {
	gotenbergcmd.Run()
}
