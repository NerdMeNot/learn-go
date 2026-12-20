package main

import (
	"fmt"
	"os"

	"github.com/hybridgroup/yzma/pkg/download"
)

const modelURL = "https://huggingface.co/QuantFactory/SmolLM2-135M-GGUF/resolve/main/SmolLM2-135M.Q4_K_M.gguf"

func main() {
	if err := download.GetWithProgress("arm64", "linux", "cpu", "", "lib", nil); err != nil {
		fmt.Fprintln(os.Stderr, "libraries:", err)
		os.Exit(1)
	}
	if err := download.GetModelWithProgress(modelURL, "models", nil); err != nil {
		fmt.Fprintln(os.Stderr, "model:", err)
		os.Exit(1)
	}
	fmt.Println("libraries in lib/, model in models/")
}
