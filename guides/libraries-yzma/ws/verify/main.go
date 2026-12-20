package main

import (
	"context"
	"fmt"
	"os"

	"github.com/hybridgroup/yzma/pkg/download"
)

func main() {
	report, err := download.VerifyInstall(context.Background(), "lib", "")
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
	fmt.Printf("release %s: %d verified, %d changed, ok=%v\n",
		report.Tag, report.Verified, report.Changed, report.OK())
	for _, f := range report.Files {
		if f.State != download.FileVerified {
			fmt.Println(" ", f.State, f.Name)
		}
	}
}
