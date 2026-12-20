package main

import (
	"fmt"
	"os"
	"time"

	"github.com/hybridgroup/yzma/pkg/llama"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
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

	batch := llama.BatchGetOne(llama.Tokenize(vocab, "Once upon a time", true, false))
	const want = 100
	generated := 0
	start := time.Now()
	for generated < want {
		if code, err := llama.Decode(ctx, batch); err != nil || code != 0 {
			return fmt.Errorf("decode: code %d, err %v", code, err)
		}
		token := llama.SamplerSample(sampler, ctx, -1)
		if llama.VocabIsEOG(vocab, token) {
			break
		}
		generated++
		batch = llama.BatchGetOne([]llama.Token{token})
	}
	elapsed := time.Since(start)
	fmt.Printf("%d tokens in %.1fs, %.0f tokens a second (%d CPUs)\n",
		generated, elapsed.Seconds(), float64(generated)/elapsed.Seconds(), llama.Threads())
	return nil
}
