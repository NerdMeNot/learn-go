package main

import (
	"fmt"
	"math"
	"strings"

	"gohelp/internal/minilm"
	"gohelp/internal/rag"
)

// embedCmd shows what an embedding is: text in, 384 numbers out, and how close two of them are.
func embedCmd(args []string) error {
	emb, err := loadModel()
	if err != nil {
		return err
	}
	one := "How do I use a copy of a library from my own disk?"
	v := emb.M.Embed(one)
	fmt.Printf("text:    %q\n", one)
	fmt.Printf("tokens:  %d\n", emb.M.Tokens(one))
	fmt.Printf("vector:  %d numbers\n", len(v))
	fmt.Printf("first 8: %s\n", floats(v[:8]))
	fmt.Printf("length:  %.4f  (the model hands back vectors of length 1)\n", math.Sqrt(rag.Dot(v, v)))

	fmt.Println("\nThree sentences from the sentence-transformers documentation, same model:")
	show(emb, []string{
		"The weather is lovely today.",
		"It's so sunny outside!",
		"He drove to the stadium.",
	})
	fmt.Println("\nOur kind of text:")
	show(emb, []string{
		one,
		"Use the replace directive to point a module at a local directory.",
		"Tag the commit and push the tag to publish a release.",
		"My sourdough did not rise.",
	})
	return nil
}

func show(emb minilm.Embedder, s []string) {
	v := make([][]float32, len(s))
	for i, t := range s {
		v[i] = emb.M.Embed(t)
	}
	for i := range s {
		fmt.Printf("  %-70s", fmt.Sprintf("%d. %s", i+1, s[i]))
		for j := range s {
			fmt.Printf(" %6.4f", rag.Cosine(v[i], v[j]))
		}
		fmt.Println()
	}
}

func floats(v []float32) string {
	var out []string
	for _, x := range v {
		out = append(out, fmt.Sprintf("%.3f", x))
	}
	return strings.Join(out, " ")
}
