package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gohelp/internal/minilm"
	"gohelp/internal/rag"
	"gohelp/internal/rag/pgstore"
	"gohelp/internal/voyage"
)

// ragOptions are the flags that say where an index is and which model embeds the questions. ask, chat, index
// and eval all take them.
type ragOptions struct {
	index    string // a file, or the word "postgres"
	embedder string // minilm, voyage or hash
	modelDir string
	search   string // bm25, vec or hybrid
}

func (r *ragOptions) register(fs *flag.FlagSet, needIndex bool) {
	def := ""
	if needIndex {
		def = filepath.Join(".gohelp", "index.gob")
	}
	fs.StringVar(&r.index, "index", def, `where the index is: a file, or "postgres" (the connection string is read from GOHELP_PG, never from an argument)`)
	fs.StringVar(&r.embedder, "embedder", "minilm", "model that embeds questions and chunks: minilm (local, needs .model/), voyage (hosted, needs VOYAGE_API_KEY) or hash (a stand-in with no weights, for tests)")
	fs.StringVar(&r.modelDir, "model-dir", ".model", "folder with model.safetensors and vocab.txt (scripts/fetch-model.sh)")
	fs.StringVar(&r.search, "search", "hybrid", "how search_docs looks: bm25, vec or hybrid")
}

func openStore(ctx context.Context, spec string) (rag.Store, error) {
	if spec == "postgres" {
		dsn := os.Getenv("GOHELP_PG")
		if dsn == "" {
			return nil, fmt.Errorf("-index postgres needs the connection string in GOHELP_PG")
		}
		return pgstore.Open(ctx, dsn, "")
	}
	if strings.Contains(spec, "://") {
		return nil, fmt.Errorf("-index takes a file or the word postgres: a connection string on the command line is visible to every user of the machine (put it in GOHELP_PG)")
	}
	return rag.OpenFileStore(spec)
}

func newEmbedder(name, modelDir string) (rag.Embedder, error) {
	switch name {
	case "hash":
		return rag.HashEmbedder{}, nil
	case "minilm":
		return minilm.LoadDir(modelDir)
	case "voyage":
		return voyage.NewFromEnv()
	}
	return nil, fmt.Errorf("unknown embedder %q (minilm, voyage or hash)", name)
}

// openIndex opens the stored index with the model that built it.
func (r *ragOptions) openIndex(ctx context.Context) (*rag.Index, func(), error) {
	store, err := openStore(ctx, r.index)
	if err != nil {
		return nil, nil, err
	}
	emb, err := newEmbedder(r.embedder, r.modelDir)
	if err != nil {
		store.Close()
		return nil, nil, err
	}
	ix, err := rag.Open(ctx, store, emb)
	if err != nil {
		store.Close()
		return nil, nil, fmt.Errorf("%s: %w", r.index, err)
	}
	return ix, func() { store.Close() }, nil
}

// indexCmd is `gohelp index [flags] DIR`: read the .md files of DIR, chunk, embed, store.
func indexCmd(ctx context.Context, args []string, e env) int {
	fs := flag.NewFlagSet("index", flag.ContinueOnError)
	fs.SetOutput(e.err)
	var ro ragOptions
	ro.register(fs, true)
	chunker := fs.String("chunker", "p120", "how to cut pages: w120, w120o30, p120, sec or doc")
	withCtx := fs.Bool("ctx", false, "put the page title and heading in front of each chunk before embedding it")
	cachePath := fs.String("cache", filepath.Join(".gohelp", "embeddings.gob"), "embeddings already computed (so changing one page re-embeds one page); empty to disable")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(e.err, "usage: gohelp index [flags] DIR")
		return 2
	}
	docs, err := rag.LoadDocs(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(e.err, "gohelp:", err)
		return 1
	}
	emb, err := newEmbedder(ro.embedder, ro.modelDir)
	if err != nil {
		fmt.Fprintln(e.err, "gohelp:", err)
		return 1
	}
	var cache *rag.Cached
	if *cachePath != "" {
		cache = rag.NewCached(emb, *cachePath)
		emb = cache
	}
	store, err := openStore(ctx, ro.index)
	if err != nil {
		fmt.Fprintln(e.err, "gohelp:", err)
		return 1
	}
	defer store.Close()

	ctx, stop := cancelOnInterrupt(ctx, e.interrupts)
	defer stop()
	ix, err := rag.Build(ctx, docs, emb, store, rag.BuildOptions{
		Chunker: *chunker, Context: *withCtx,
		Progress: func(done, total int) { fmt.Fprintf(e.err, "\rembedding %d/%d", done, total) },
	})
	fmt.Fprintln(e.err)
	if cache != nil {
		cache.Save() // keep what was paid for even if the build failed halfway
	}
	if err != nil {
		if ctx.Err() != nil {
			fmt.Fprintln(e.err, "stopped by Ctrl-C. The index that was there before is unchanged.")
			return 130
		}
		fmt.Fprintln(e.err, "gohelp:", err)
		return 1
	}
	fmt.Fprintf(e.out, "indexed %d pages into %d chunks (%s, context %v) with %s, %d numbers each\n", ix.Meta.Docs, len(ix.Chunks()), ix.Meta.Chunker, ix.Meta.Context, ix.Meta.Embedder, ix.Meta.Dim)
	if cache != nil {
		fmt.Fprintf(e.out, "embedded %d texts, %d came from the cache\n", cache.Calls, len(ix.Chunks())-cache.Calls)
	}
	fmt.Fprintf(e.out, "stored in %s\n", ro.index)
	return 0
}

// evalCmd is `gohelp eval [flags]`: ask the frozen questions of the index in each search mode.
func evalCmd(ctx context.Context, args []string, e env) int {
	fs := flag.NewFlagSet("eval", flag.ContinueOnError)
	fs.SetOutput(e.err)
	var ro ragOptions
	ro.register(fs, true)
	questions := fs.String("questions", filepath.Join("docs", "questions.json"), "a frozen question set (its checksum is checked)")
	modes := fs.String("modes", "bm25,vec,hybrid", "search modes to compare")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	qs, err := rag.LoadQuestions(*questions)
	if err != nil {
		fmt.Fprintln(e.err, "gohelp:", err)
		return 1
	}
	ix, closeIx, err := ro.openIndex(ctx)
	if err != nil {
		fmt.Fprintln(e.err, "gohelp:", err)
		return 1
	}
	defer closeIx()
	ctx, stop := cancelOnInterrupt(ctx, e.interrupts)
	defer stop()
	return printEval(ctx, e.out, e.err, ix, qs, *questions, *modes)
}

func printEval(ctx context.Context, out, errw io.Writer, ix *rag.Index, qs []rag.Question, file, modes string) int {
	fmt.Fprintf(out, "index: %d chunks, %s, context %v, %s\n", len(ix.Chunks()), ix.Meta.Chunker, ix.Meta.Context, ix.Meta.Embedder)
	fmt.Fprintf(out, "questions: %s (%d)\n\n", filepath.Base(file), len(qs))
	fmt.Fprintf(out, "%-8s %5s %5s %6s %8s\n", "search", "R@1", "R@5", "MRR", "words@5")
	for _, name := range strings.Split(modes, ",") {
		m, err := rag.ParseMode(name)
		if err != nil {
			fmt.Fprintln(errw, "gohelp:", err)
			return 2
		}
		r, err := rag.Evaluate(ctx, string(m), qs, ix.Chunks(), ix.Searcher(m))
		if err != nil {
			fmt.Fprintln(errw, "gohelp:", err)
			return 1
		}
		fmt.Fprintf(out, "%-8s %5.2f %5.2f %6.3f %8.0f\n", m, r.RecallAt(1), r.RecallAt(5), r.MRR(), r.WordsAt5)
	}
	return 0
}
