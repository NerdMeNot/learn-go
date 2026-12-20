package main

import (
	"fmt"

	"github.com/hybridgroup/yzma/pkg/download"
	"github.com/hybridgroup/yzma/pkg/llama"
)

func main() {
	err := download.GetWithProgress("arm64", "linux", "cpu", "v1.0.0", "oldlib", nil)
	if err != nil {
		fmt.Println("download:", err)
		return
	}
	fmt.Println("load:", llama.Load("oldlib"))
}
