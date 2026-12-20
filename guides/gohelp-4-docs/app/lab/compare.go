package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"gohelp/internal/rag"
)

// compareCmd scores setups on a frozen question file: the same exam for every change. A setup is
// chunker[+ctx]/mode, for example p120/vec or p120+ctx/hybrid. Besides the three modes gohelp has, there is
// "vecq": vector search where the question first loses its filler words, a change that sounds helpful.
func compareCmd(args []string) error {
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	qfile := fs.String("questions", "questions.json", "a frozen question file in docs/")
	diff := fs.Bool("diff", false, "instead of totals: for two setups, how many questions got better, worse or stayed")
	if err := fs.Parse(args); err != nil {
		return err
	}
	qs, err := loadQuestions(*qfile)
	if err != nil {
		return err
	}
	docs, err := rag.LoadDocs(docsDir)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	emb, _, err := cachedModel()
	if err != nil {
		return err
	}
	defer emb.Save()

	indexes := map[string]*rag.Index{}
	var results []rag.Result
	for _, setup := range fs.Args() {
		chunker, mode, ok := strings.Cut(setup, "/")
		if !ok {
			return fmt.Errorf("%q: a setup looks like p120/vec", setup)
		}
		withCtx := strings.HasSuffix(chunker, "+ctx")
		chunker = strings.TrimSuffix(chunker, "+ctx")
		key := fmt.Sprint(chunker, withCtx)
		ix := indexes[key]
		if ix == nil {
			if ix, err = build(ctx, docs, emb, chunker, withCtx); err != nil {
				return err
			}
			indexes[key] = ix
		}
		var s rag.Searcher
		if mode == "vecq" {
			s = noFiller{ix.Searcher(rag.Vector)}
		} else {
			m, err := rag.ParseMode(mode)
			if err != nil {
				return err
			}
			s = ix.Searcher(m)
		}
		r, err := rag.Evaluate(ctx, setup, qs, ix.Chunks(), s)
		if err != nil {
			return err
		}
		results = append(results, r)
	}
	if *diff {
		if len(results) != 2 {
			return fmt.Errorf("-diff takes two setups")
		}
		a, b := results[0], results[1]
		better, worse, same := 0, 0, 0
		for i := range qs {
			switch {
			case rag.Better(b.Ranks[i], a.Ranks[i]):
				better++
			case rag.Better(a.Ranks[i], b.Ranks[i]):
				worse++
			default:
				same++
			}
		}
		fmt.Printf("%s -> %s on %d questions: %d found earlier, %d found later (or lost), %d unchanged\n", a.Name, b.Name, len(qs), better, worse, same)
		return nil
	}
	fmt.Printf("%-20s %5s %5s %5s %6s %8s %7s\n", "setup", "R@1", "R@5", "R@10", "MRR", "words@5", "R@600w")
	for _, r := range results {
		fmt.Printf("%-20s %5.2f %5.2f %5.2f %6.3f %8.0f %7.2f\n", r.Name, r.RecallAt(1), r.RecallAt(5), r.RecallAt(10), r.MRR(), r.WordsAt5, r.RecallWithin(600))
	}
	return nil
}

// noFiller wraps a searcher so that the question loses words like "how", "do" and "I" before it is embedded.
type noFiller struct{ rag.Searcher }

func (n noFiller) Search(ctx context.Context, q string, k int) ([]rag.Hit, error) {
	return n.Searcher.Search(ctx, strings.Join(rag.Tokens{StopWord: true}.Split(q), " "), k)
}
