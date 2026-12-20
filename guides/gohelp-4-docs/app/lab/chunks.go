package main

import (
	"flag"
	"fmt"
	"strings"

	"gohelp/internal/minilm"
	"gohelp/internal/rag"
)

// chunksCmd looks at how a way of cutting the docs treats the answers, before any search runs.
func chunksCmd(args []string) error {
	fs := flag.NewFlagSet("chunks", flag.ContinueOnError)
	show := fs.String("show", "", "question id: print the chunk(s) around its answer")
	broken := fs.Bool("broken", false, "list the questions whose answer no chunk holds whole")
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
	emb, err := loadModel()
	if err != nil {
		return err
	}
	cut := func(name string) ([]rag.Chunk, error) {
		ch, err := rag.ParseChunker(name)
		if err != nil {
			return nil, err
		}
		return ch.CutAll(docs), nil
	}

	if *broken || *show != "" {
		chunks, err := cut(fs.Arg(0))
		if err != nil {
			return err
		}
		for _, q := range qs {
			if *broken {
				ok := false
				for _, c := range chunks {
					ok = ok || q.IsHit(c)
				}
				if !ok {
					fmt.Printf("%s  %s\n", q.ID, q.Q)
				}
				continue
			}
			if q.ID != *show {
				continue
			}
			fmt.Printf("Q: %s\nanswer: %s\n\n", q.Q, q.Answers[0])
			for i, c := range chunks {
				if strings.Contains(c.Text, rag.Squash(q.Answers[0][:min(len(q.Answers[0]), 25)])) {
					fmt.Printf("chunk %d (%s, %d words) ends: ...%s\n", c.ID, c.Doc, c.Words(), tail(c.Text, 90))
					if i+1 < len(chunks) {
						fmt.Printf("chunk %d starts: %s...\n", chunks[i+1].ID, clip(chunks[i+1].Text, 90))
					}
				}
			}
		}
		return nil
	}

	fmt.Printf("%-8s %7s %9s %10s %12s %15s %13s\n", "chunker", "chunks", "avg words", "avg tokens", "over 256 tok", "answers intact", "answer unseen")
	for _, name := range fs.Args() {
		chunks, err := cut(name)
		if err != nil {
			return err
		}
		var words, toks float64
		over := 0
		for _, c := range chunks {
			words += float64(c.Words())
			t := emb.M.Tokens(c.Text)
			toks += float64(t)
			if t > minilm.MaxTokens {
				over++
			}
		}
		intact, unseen := 0, 0
		for _, q := range qs {
			found, seen := false, false
			for _, c := range chunks {
				if !q.IsHit(c) {
					continue
				}
				found = true
				// the model only reads the first 256 tokens of a chunk: does the answer start before the cut?
				for _, a := range q.Answers {
					if i := strings.Index(c.Text, rag.Squash(a)); i >= 0 && emb.M.Tokens(c.Text[:i]) < minilm.MaxTokens-1 {
						seen = true
					}
				}
			}
			if found {
				intact++
				if !seen {
					unseen++
				}
			}
		}
		n := float64(len(chunks))
		fmt.Printf("%-8s %7d %9.0f %10.0f %12d %12d/%d %13d\n", name, len(chunks), words/n, toks/n, over, intact, len(qs), unseen)
	}
	return nil
}

func tail(s string, n int) string { return s[max(0, len(s)-n):] }
