package main

import (
	"fmt"
	"os"

	"github.com/hybridgroup/yzma/pkg/llama"
)

func main() {
	if err := run("The capital of France is"); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(prompt string) error {
	if err := llama.Load("lib"); err != nil {
		return err
	}
	llama.LogSet(llama.LogSilent())
	if err := llama.Init(); err != nil {
		return err
	}
	defer llama.Close()

	model, err := llama.ModelLoadFromFile("models/SmolLM2-135M.Q4_K_M.gguf", llama.ModelDefaultParams())
	if err != nil {
		return err
	}
	defer llama.ModelFree(model)

	ctx, err := llama.InitFromModel(model, llama.ContextDefaultParams())
	if err != nil {
		return err
	}
	defer llama.Free(ctx)

	vocab := llama.ModelGetVocab(model)
	sampler := llama.SamplerChainInit(llama.SamplerChainDefaultParams())
	llama.SamplerChainAdd(sampler, llama.SamplerInitGreedy())

	fmt.Print(prompt)
	batch := llama.BatchGetOne(llama.Tokenize(vocab, prompt, true, false))
	buf := make([]byte, 64)
	for i := 0; i < 20; i++ {
		code, err := llama.Decode(ctx, batch)
		if err != nil {
			return err
		}
		if code != 0 {
			return fmt.Errorf("decode: llama.cpp returned %d", code)
		}
		token := llama.SamplerSample(sampler, ctx, -1)
		if llama.VocabIsEOG(vocab, token) {
			break
		}
		n := llama.TokenToPiece(vocab, token, buf, 0, true)
		fmt.Print(string(buf[:n]))
		batch = llama.BatchGetOne([]llama.Token{token})
	}
	fmt.Println()
	return nil
}
