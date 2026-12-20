package rag

import (
	"context"
	"fmt"
	"strings"
)

// BuildOptions say how to turn documents into an index.
type BuildOptions struct {
	Chunker string // see ParseChunker; default "p120"
	Context bool   // embed and keyword-index "title > heading: text" instead of the bare text
	Batch   int    // texts per Embed call; default 32. Hosted models cap the batch, and a failed batch is all lost
	// Progress, if set, is called after each batch with how many chunks are embedded so far.
	Progress func(done, total int)
}

// Index is a searchable set of chunks: keyword search in memory over the chunk texts, and vector search in
// the Store. Searching is safe for concurrent use.
type Index struct {
	Meta   Meta
	chunks []Chunk
	bm25   *BM25
	store  Store
	emb    Embedder
}

// Build chunks the documents, embeds the chunks (in batches, stopping when ctx ends), stores them, and
// returns the index. An index that fails halfway leaves the old one in the store, untouched.
func Build(ctx context.Context, docs []Doc, emb Embedder, store Store, opt BuildOptions) (*Index, error) {
	if opt.Chunker == "" {
		opt.Chunker = "p120"
	}
	if opt.Batch <= 0 {
		opt.Batch = 32
	}
	ch, err := ParseChunker(opt.Chunker)
	if err != nil {
		return nil, err
	}
	chunks := ch.CutAll(docs)
	if len(chunks) == 0 {
		return nil, fmt.Errorf("the documents have no text to index")
	}
	texts := make([]string, len(chunks))
	for i, c := range chunks {
		texts[i] = c.Indexed(opt.Context)
	}
	vecs := make([][]float32, 0, len(chunks))
	for start := 0; start < len(texts); start += opt.Batch {
		end := min(start+opt.Batch, len(texts))
		got, err := emb.Embed(ctx, texts[start:end], false)
		if err != nil {
			return nil, fmt.Errorf("embedding chunks %d-%d of %d: %w", start, end-1, len(texts), err)
		}
		if len(got) != end-start {
			return nil, fmt.Errorf("%s returned %d vectors for %d texts", emb.Name(), len(got), end-start)
		}
		vecs = append(vecs, got...)
		if opt.Progress != nil {
			opt.Progress(end, len(texts))
		}
	}
	meta := Meta{Embedder: emb.Name(), Dim: len(vecs[0]), Chunker: opt.Chunker, Context: opt.Context, Docs: len(docs)}
	if err := store.Replace(ctx, meta, chunks, vecs); err != nil {
		return nil, err
	}
	return newIndex(meta, chunks, store, emb), nil
}

// Open loads an index from the store. emb must be the model that built it (ErrEmbedderMismatch otherwise).
func Open(ctx context.Context, store Store, emb Embedder) (*Index, error) {
	meta, chunks, err := store.Load(ctx)
	if err != nil {
		return nil, err
	}
	if meta.Embedder != emb.Name() {
		return nil, fmt.Errorf("%w: the index has %s vectors, and the model in hand is %s", ErrEmbedderMismatch, meta.Embedder, emb.Name())
	}
	return newIndex(meta, chunks, store, emb), nil
}

func newIndex(meta Meta, chunks []Chunk, store Store, emb Embedder) *Index {
	texts := make([]string, len(chunks))
	for i, c := range chunks {
		texts[i] = c.Indexed(meta.Context)
	}
	return &Index{Meta: meta, chunks: chunks, bm25: NewBM25(texts, Tokens{StopWord: true}), store: store, emb: emb}
}

// Chunks returns the chunks, indexed by ID. Do not change them.
func (ix *Index) Chunks() []Chunk { return ix.chunks }

// Mode picks how to search.
type Mode string

const (
	Keyword Mode = "bm25"   // words that appear in the chunk
	Vector  Mode = "vec"    // meaning, as the embedding model sees it
	Hybrid  Mode = "hybrid" // both lists fused by rank (RRF)
)

// Modes is every mode, in the order eval prints them.
var Modes = []Mode{Keyword, Vector, Hybrid}

func ParseMode(s string) (Mode, error) {
	switch m := Mode(strings.TrimSpace(s)); m {
	case Keyword, Vector, Hybrid:
		return m, nil
	}
	return "", fmt.Errorf("unknown search mode %q (bm25, vec or hybrid)", s)
}

// Searcher returns the index as a Searcher in the given mode.
func (ix *Index) Searcher(m Mode) Searcher {
	switch m {
	case Keyword:
		return ix.bm25
	case Vector:
		return storeSearcher{ix}
	}
	return Fuse{[]Searcher{ix.bm25, storeSearcher{ix}}}
}

// storeSearcher embeds the question and asks the store for the nearest chunks.
type storeSearcher struct{ ix *Index }

func (s storeSearcher) Search(ctx context.Context, query string, k int) ([]Hit, error) {
	q, err := s.ix.emb.Embed(ctx, []string{query}, true)
	if err != nil {
		return nil, err
	}
	if len(q) != 1 {
		return nil, errBadEmbedding(s.ix.emb.Name(), len(q))
	}
	hits, err := s.ix.store.Nearest(ctx, q[0], k)
	if err != nil {
		return nil, err
	}
	for _, h := range hits {
		if h.Chunk < 0 || h.Chunk >= len(s.ix.chunks) {
			return nil, fmt.Errorf("the store returned chunk %d but the index has %d: it was replaced by another run; open it again", h.Chunk, len(s.ix.chunks))
		}
	}
	return hits, nil
}

// Passage is a hit with its chunk.
type Passage struct {
	Chunk
	Score float64
}

// Search returns the k best chunks for the question.
func (ix *Index) Search(ctx context.Context, query string, k int, mode Mode) ([]Passage, error) {
	hits, err := ix.Searcher(mode).Search(ctx, query, k)
	if err != nil {
		return nil, err
	}
	out := make([]Passage, len(hits))
	for i, h := range hits {
		out[i] = Passage{ix.chunks[h.Chunk], h.Score}
	}
	return out, nil
}
