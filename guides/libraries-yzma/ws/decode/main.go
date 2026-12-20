package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/hybridgroup/yzma/pkg/llama"
)

func main() {
	check(llama.Load("lib"))
	llama.LogSet(llama.LogSilent())
	check(llama.Init())

	model, err := llama.ModelLoadFromFile("models/SmolLM2-135M.Q4_K_M.gguf", llama.ModelDefaultParams())
	check(err)
	params := llama.ContextDefaultParams()
	ctx, err := llama.InitFromModel(model, params)
	check(err)
	fmt.Println("the model was trained on", llama.ModelNCtxTrain(model), "tokens")
	fmt.Println("the context holds", params.NCtx, "tokens, and takes", params.NBatch, "at a time")

	vocab := llama.ModelGetVocab(model)
	for _, words := range []int{100, 600} {
		tokens := llama.Tokenize(vocab, strings.Repeat("go ", words), true, false)
		code, err := llama.Decode(ctx, llama.BatchGetOne(tokens))
		fmt.Printf("%d tokens: code=%d err=%v\n", len(tokens), code, err)
	}
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
