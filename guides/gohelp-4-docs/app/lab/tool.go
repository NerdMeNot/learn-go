package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"

	"gohelp/internal/rag"
)

// toolCmd runs the search_docs tool by hand and prints what it returns: the text that goes back to the model.
func toolCmd(args []string) error {
	fs := flag.NewFlagSet("tool", flag.ContinueOnError)
	index := fs.String("index", ".gohelp/index.gob", "an index built by gohelp index")
	k := fs.Int("k", 3, "passages")
	mode := fs.String("search", "hybrid", "bm25, vec or hybrid")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ctx := context.Background()
	emb, err := loadModel()
	if err != nil {
		return err
	}
	store, err := rag.OpenFileStore(*index)
	if err != nil {
		return err
	}
	defer store.Close()
	ix, err := rag.Open(ctx, store, emb)
	if err != nil {
		return err
	}
	m, err := rag.ParseMode(*mode)
	if err != nil {
		return err
	}
	in, _ := json.Marshal(map[string]any{"query": fs.Arg(0), "k": *k})
	out, err := rag.SearchTool{Index: ix, Mode: m}.Run(ctx, in)
	if err != nil {
		return err
	}
	fmt.Print(out)
	return nil
}
