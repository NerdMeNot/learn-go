package main

import (
	"fmt"

	"github.com/unidoc/unioffice/v2/common/license"
)

func main() {
	err := license.SetMeteredKey("this-is-not-a-real-key")
	fmt.Println("SetMeteredKey:", err)
	fmt.Println("licensed:", license.GetLicenseKey().IsLicensed())
}
