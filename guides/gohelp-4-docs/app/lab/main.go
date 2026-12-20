// lab is not part of gohelp. It is a few small programs that look inside the pipeline, so the page can show
// what search does before and after each change. Everything in them comes from gohelp/internal/rag and
// gohelp/internal/minilm; the numbers they print are the numbers gohelp eval would print for the same setup.
//
//	lab keyword  [-chunker p120] [-stop] [-k 3] QUESTION-ID-OR-TEXT...
//	lab embed
//	lab chunks   [-broken | -show Qid] CHUNKER...
//	lab compare  [-questions FILE] [-diff] SETUP...        SETUP is chunker[+ctx]/mode, mode bm25 vec vecq hybrid
//	lab scores
//	lab tool     [-index FILE] [-k N] QUERY                what the model is handed back by search_docs
//	lab pgcheck                                            the file store and PostgreSQL, question by question
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"gohelp/internal/minilm"
	"gohelp/internal/rag"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: lab keyword|embed|chunks|compare|scores|tool|pgcheck ...")
		os.Exit(2)
	}
	cmds := map[string]func(args []string) error{
		"keyword": keywordCmd, "embed": embedCmd, "chunks": chunksCmd, "compare": compareCmd,
		"scores": scoresCmd, "tool": toolCmd, "pgcheck": pgcheckCmd,
	}
	run, ok := cmds[os.Args[1]]
	if !ok {
		fmt.Fprintln(os.Stderr, "lab: unknown command", os.Args[1])
		os.Exit(2)
	}
	if err := run(os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "lab:", err)
		os.Exit(1)
	}
}

// Where things are. The model lives in .model/ next to the project, the docs in docs/.
const (
	docsDir  = "docs"
	modelDir = ".model"
)

func questionsFile(name string) string { return filepath.Join(docsDir, name) }

func loadQuestions(name string) ([]rag.Question, error) {
	return rag.LoadQuestions(questionsFile(name))
}

func loadModel() (minilm.Embedder, error) { return minilm.LoadDir(modelDir) }

// cachedModel is the model with a file of vectors it has already computed, so that trying another way of
// cutting the docs only embeds the pieces it has not seen. The cache is keyed by model, query/document and text.
func cachedModel() (*rag.Cached, minilm.Embedder, error) {
	m, err := loadModel()
	if err != nil {
		return nil, m, err
	}
	return rag.NewCached(m, filepath.Join(".gohelp", "lab-embeddings.gob")), m, nil
}

// build makes an index of the docs the way gohelp index does (rag.Build), in memory.
func build(ctx context.Context, docs []rag.Doc, emb rag.Embedder, chunker string, withCtx bool) (*rag.Index, error) {
	return rag.Build(ctx, docs, emb, rag.NewMemStore(), rag.BuildOptions{Chunker: chunker, Context: withCtx})
}
