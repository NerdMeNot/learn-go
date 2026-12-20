package main

import (
	"fmt"

	"github.com/unidoc/unipdf/v5/common/license"
)

func main() {
	fmt.Println("licence key:", license.SetLicenseKey("not a real key", "me"))
	fmt.Println("metered key:", license.SetMeteredKey("not-a-real-key"))
}
