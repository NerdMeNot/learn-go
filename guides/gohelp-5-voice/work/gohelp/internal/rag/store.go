package rag

import (
	"context"
	"encoding/gob"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

// Meta says what an index was built from. It is stored with the index, because a vector means something only
// next to the model that made it.
type Meta struct {
	Embedder string // Embedder.Name() of the model that embedded the chunks
	Dim      int    // length of every vector
	Chunker  string // "p120"
	Context  bool   // whether the title and heading were put in front of each chunk before embedding
	Docs     int
}

// Errors an index can return, for errors.Is.
var (
	// ErrEmbedderMismatch: the index was built with one model and is being searched with another. Both run
	// without complaint and return nonsense, which is why it is checked.
	ErrEmbedderMismatch = errors.New("the index was built with a different embedding model")
	// ErrNoIndex: nothing has been indexed here yet.
	ErrNoIndex = errors.New("there is no index here yet (run gohelp index first)")
)

func errDimension(name string, query, doc int) error {
	return fmt.Errorf("%w: %s gave a vector of %d numbers, the index holds vectors of %d", ErrEmbedderMismatch, name, query, doc)
}

func errBadEmbedding(name string, got int) error {
	return fmt.Errorf("%s returned %d vectors for one text", name, got)
}

// Store keeps an index: the chunks, and a vector for each. MemStore is the in-process one (optionally saved
// to a file); pgstore.Store keeps them in PostgreSQL with pgvector.
type Store interface {
	// Replace swaps the whole index for this one, all at once: a search that runs meanwhile sees the old
	// index or the new one, never half of each. vecs[i] belongs to chunks[i]; chunks[i].ID must be i.
	Replace(ctx context.Context, meta Meta, chunks []Chunk, vecs [][]float32) error
	// Load returns what was stored, or ErrNoIndex.
	Load(ctx context.Context) (Meta, []Chunk, error)
	// Nearest returns the k chunks whose vectors are closest to q (cosine), best first, Score = cosine.
	// A store that cannot compare q with its vectors returns ErrEmbedderMismatch.
	Nearest(ctx context.Context, q []float32, k int) ([]Hit, error)
	Close() error
}

// ---- in memory

// MemStore keeps the index in memory. With a Path it also keeps a file: Replace writes it (through a temporary
// file and a rename), and OpenFileStore reads it back.
type MemStore struct {
	Path string

	mu     sync.RWMutex
	have   bool
	meta   Meta
	chunks []Chunk
	vecs   [][]float32
}

func NewMemStore() *MemStore { return &MemStore{} }

type fileForm struct {
	Meta   Meta
	Chunks []Chunk
	Vecs   [][]float32
}

// OpenFileStore opens the index saved at path. A file that is not there is an empty store (Load says
// ErrNoIndex); a file that is there but unreadable is an error, not an empty store.
func OpenFileStore(path string) (*MemStore, error) {
	s := &MemStore{Path: path}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var ff fileForm
	if err := gob.NewDecoder(f).Decode(&ff); err != nil {
		return nil, fmt.Errorf("%s is not an index this program wrote (%v): delete it and run index again", path, err)
	}
	s.have, s.meta, s.chunks, s.vecs = true, ff.Meta, ff.Chunks, ff.Vecs
	return s, nil
}

func checkShape(chunks []Chunk, vecs [][]float32) error {
	if len(chunks) != len(vecs) {
		return fmt.Errorf("%d chunks but %d vectors", len(chunks), len(vecs))
	}
	for i, c := range chunks {
		if c.ID != i {
			return fmt.Errorf("chunk %d has ID %d: IDs are positions", i, c.ID)
		}
		if i > 0 && len(vecs[i]) != len(vecs[0]) {
			return fmt.Errorf("vector %d has %d numbers, vector 0 has %d", i, len(vecs[i]), len(vecs[0]))
		}
	}
	return nil
}

func (s *MemStore) Replace(ctx context.Context, meta Meta, chunks []Chunk, vecs [][]float32) error {
	if err := checkShape(chunks, vecs); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.Path != "" {
		if err := writeFile(s.Path, fileForm{meta, chunks, vecs}); err != nil {
			return err
		}
	}
	s.mu.Lock()
	s.have, s.meta, s.chunks, s.vecs = true, meta, chunks, vecs
	s.mu.Unlock()
	return nil
}

func writeFile(path string, ff fileForm) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".index-*")
	if err != nil {
		return err
	}
	err = gob.NewEncoder(tmp).Encode(ff)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func (s *MemStore) Load(ctx context.Context) (Meta, []Chunk, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.have {
		return Meta{}, nil, ErrNoIndex
	}
	return s.meta, s.chunks, nil
}

func (s *MemStore) Nearest(ctx context.Context, q []float32, k int) ([]Hit, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.have {
		return nil, ErrNoIndex
	}
	if s.meta.Dim != len(q) {
		return nil, errDimension(s.meta.Embedder, len(q), s.meta.Dim)
	}
	hits := make([]Hit, len(s.vecs))
	for i, v := range s.vecs {
		hits[i] = Hit{i, Cosine(q, v)}
	}
	sort.SliceStable(hits, func(a, b int) bool { return hits[a].Score > hits[b].Score })
	return hits[:min(max(k, 0), len(hits))], nil
}

func (s *MemStore) Close() error { return nil }
