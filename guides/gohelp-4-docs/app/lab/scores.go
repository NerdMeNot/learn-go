package main

import (
	"context"
	"fmt"
	"sort"

	"gohelp/internal/rag"
)

// Written before looking at any scores.
var offTopic = []string{
	"What is the capital of France?",
	"How do I bake sourdough bread?",
	"What is the best way to center a div?",
	"How do I start a goroutine?",
	"How do I write a unit test in Go?",
	"How do I read a file line by line in Go?",
}

// scoresCmd looks at how close the best chunk is, for questions the docs answer and ones they don't.
func scoresCmd(args []string) error {
	ctx := context.Background()
	qs, err := loadQuestions("questions.json")
	if err != nil {
		return err
	}
	docs, err := rag.LoadDocs(docsDir)
	if err != nil {
		return err
	}
	emb, _, err := cachedModel()
	if err != nil {
		return err
	}
	defer emb.Save()
	ix, err := build(ctx, docs, emb, "p120", false)
	if err != nil {
		return err
	}
	best := func(q string) (float64, rag.Chunk, error) {
		p, err := ix.Search(ctx, q, 1, rag.Vector)
		if err != nil || len(p) == 0 {
			return 0, rag.Chunk{}, fmt.Errorf("search %q: %v", q, err)
		}
		return p[0].Score, p[0].Chunk, nil
	}
	var in []float64
	for _, q := range qs {
		sc, _, err := best(q.Q)
		if err != nil {
			return err
		}
		in = append(in, sc)
	}
	sort.Float64s(in)
	fmt.Printf("best-chunk cosine, %d questions the docs answer: lowest %.2f, median %.2f, highest %.2f\n\n", len(in), in[0], in[len(in)/2], in[len(in)-1])
	var out []float64
	for _, q := range offTopic {
		sc, c, err := best(q)
		if err != nil {
			return err
		}
		out = append(out, sc)
		fmt.Printf("  %.2f  %-44s -> %s\n", sc, q, c.Doc)
	}
	fmt.Println()
	for _, t := range []float64{0.2, 0.3, 0.4, 0.5} {
		refusedIn, answeredOut := 0, 0
		for _, sc := range in {
			if sc < t {
				refusedIn++
			}
		}
		for _, sc := range out {
			if sc >= t {
				answeredOut++
			}
		}
		fmt.Printf("  threshold %.1f: turns away %2d of %d real questions, lets through %d of %d off-topic ones\n", t, refusedIn, len(in), answeredOut, len(out))
	}
	return nil
}
