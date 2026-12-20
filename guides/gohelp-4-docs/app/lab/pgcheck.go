package main

import (
	"context"
	"fmt"
	"os"
	"slices"

	"gohelp/internal/rag"
	"gohelp/internal/rag/pgstore"
)

// pgcheckCmd asks every frozen question of the same index twice, once from the file store (a loop in Go) and
// once from PostgreSQL, and compares the five chunks each returns.
func pgcheckCmd(args []string) error {
	ctx := context.Background()
	qs, err := loadQuestions("questions.json")
	if err != nil {
		return err
	}
	emb, _, err := cachedModel()
	if err != nil {
		return err
	}
	defer emb.Save()
	mem, err := rag.OpenFileStore(".gohelp/index.gob")
	if err != nil {
		return err
	}
	pg, err := pgstore.Open(ctx, os.Getenv("GOHELP_PG"), "")
	if err != nil {
		return err
	}
	defer pg.Close()
	a, err := rag.Open(ctx, mem, emb)
	if err != nil {
		return err
	}
	b, err := rag.Open(ctx, pg, emb)
	if err != nil {
		return err
	}
	same := 0
	for _, q := range qs {
		x, err := a.Searcher(rag.Vector).Search(ctx, q.Q, 5)
		if err != nil {
			return err
		}
		y, err := b.Searcher(rag.Vector).Search(ctx, q.Q, 5)
		if err != nil {
			return err
		}
		ids := func(h []rag.Hit) []int {
			var out []int
			for _, e := range h {
				out = append(out, e.Chunk)
			}
			return out
		}
		if slices.Equal(ids(x), ids(y)) {
			same++
		} else {
			fmt.Printf("%s differs: file %v, postgres %v\n", q.ID, ids(x), ids(y))
		}
	}
	fmt.Printf("%d of %d questions: PostgreSQL and the loop in Go return the same five chunks in the same order\n", same, len(qs))
	return nil
}
