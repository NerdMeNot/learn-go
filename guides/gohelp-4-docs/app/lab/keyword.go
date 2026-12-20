package main

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"gohelp/internal/rag"
)

// keywordCmd searches the chunks by words alone (BM25). Arguments are question ids from questions.json, or any text.
func keywordCmd(args []string) error {
	fs := flag.NewFlagSet("keyword", flag.ContinueOnError)
	chunker := fs.String("chunker", "p120", "how to cut the docs")
	k := fs.Int("k", 3, "results to show")
	stop := fs.Bool("stop", false, `leave out filler words like "how" and "do" (this is what gohelp's bm25 mode does)`)
	if err := fs.Parse(args); err != nil {
		return err
	}
	docs, err := rag.LoadDocs(docsDir)
	if err != nil {
		return err
	}
	qs, err := loadQuestions("questions.json")
	if err != nil {
		return err
	}
	byID := map[string]rag.Question{}
	for _, q := range qs {
		byID[q.ID] = q
	}
	ch, err := rag.ParseChunker(*chunker)
	if err != nil {
		return err
	}
	chunks := ch.CutAll(docs)
	texts := make([]string, len(chunks))
	for i, c := range chunks {
		texts[i] = c.Text
	}
	fmt.Printf("%d docs, %d chunks (%s)\n", len(docs), len(chunks), *chunker)
	search := rag.NewBM25(texts, rag.Tokens{StopWord: *stop})
	for _, arg := range fs.Args() {
		q, ok := byID[arg]
		if !ok {
			q = rag.Question{Q: arg}
		}
		fmt.Printf("\nQ: %s\n", q.Q)
		hits, err := search.Search(context.Background(), q.Q, *k)
		if err != nil {
			return err
		}
		if len(hits) == 0 {
			fmt.Println("   (no chunk shares a word with the question)")
		}
		for i, h := range hits {
			c := chunks[h.Chunk]
			mark := " "
			if q.IsHit(c) {
				mark = "*"
			}
			fmt.Printf(" %s %d. %-22s %5.2f  %s...\n", mark, i+1, c.Doc, h.Score, clip(c.Text, 90))
		}
		if len(q.Answers) > 0 {
			found := 0
			for _, c := range chunks {
				if q.IsHit(c) {
					found++
				}
			}
			fmt.Printf("   (* = has the answer; %d chunk(s) in the docs do)\n", found)
		}
	}
	return nil
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return strings.TrimSpace(s[:n])
}
