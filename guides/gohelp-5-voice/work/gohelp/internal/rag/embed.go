package rag

import (
	"context"
	"crypto/sha256"
	"encoding/gob"
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"path/filepath"
	"sync"
)

// Embedder turns texts into vectors. Query and document are told apart because some models (Voyage's, for
// one) embed them with a different prompt.
//
// Name identifies the model: an index built with one model cannot be searched with another (the numbers mean
// nothing to each other), and the index remembers the name to refuse that.
type Embedder interface {
	Name() string
	Embed(ctx context.Context, texts []string, query bool) ([][]float32, error)
}

// Dot is cosine similarity when both vectors have length 1.
func Dot(a, b []float32) float64 {
	var s float64
	for i := range a {
		s += float64(a[i]) * float64(b[i])
	}
	return s
}

// Cosine is the cosine of the angle between two vectors, whatever their lengths.
func Cosine(a, b []float32) float64 { return Dot(a, b) / math.Sqrt(Dot(a, a)*Dot(b, b)) }

// ---- the stand-in

// HashEmbedder is a deterministic stand-in for a real model, so the pipeline runs with no weights, no
// network and no key: each word (and each pair of neighbouring words) is hashed to a few of Dim slots with a
// sign, and the vector is normalised. Texts that share words get close vectors; it knows nothing about
// meaning ("directory" and "folder" are strangers). Use it to test the plumbing, never to judge quality.
type HashEmbedder struct{ Dim int }

func (h HashEmbedder) Name() string {
	return fmt.Sprintf("hash-%d", h.dim())
}

func (h HashEmbedder) dim() int {
	if h.Dim <= 0 {
		return 256
	}
	return h.Dim
}

func (h HashEmbedder) Embed(ctx context.Context, texts []string, query bool) ([][]float32, error) {
	out := make([][]float32, len(texts))
	tok := Tokens{Stem: true, StopWord: true}
	for i, t := range texts {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		v := make([]float32, h.dim())
		words := tok.Split(t)
		add := func(s string, w float32) {
			f := fnv.New64a()
			f.Write([]byte(s))
			sum := f.Sum64()
			sign := float32(1)
			if sum&1 == 1 {
				sign = -1
			}
			v[(sum>>1)%uint64(len(v))] += sign * w
		}
		for j, w := range words {
			add(w, 1)
			if j > 0 {
				add(words[j-1]+" "+w, 0.5)
			}
		}
		var norm float64
		for _, x := range v {
			norm += float64(x) * float64(x)
		}
		if norm > 0 {
			inv := float32(1 / math.Sqrt(norm))
			for j := range v {
				v[j] *= inv
			}
		}
		out[i] = v
	}
	return out, nil
}

// ---- the cache

// Cached remembers every vector it has been asked for, in a file, so that the next run does not pay again
// (an index rebuilt after one page changed re-embeds only that page's chunks). The key is the model's name,
// whether it was a query, and the text: the original keyed on the text alone, which silently serves vectors
// from the old model after you switch to a new one.
type Cached struct {
	Inner Embedder
	Path  string

	mu    sync.Mutex
	m     map[[32]byte][]float32
	Calls int // texts that had to be embedded for real
}

func NewCached(inner Embedder, path string) *Cached {
	c := &Cached{Inner: inner, Path: path, m: map[[32]byte][]float32{}}
	if f, err := os.Open(path); err == nil {
		defer f.Close()
		gob.NewDecoder(f).Decode(&c.m) // a damaged cache is an empty cache
	}
	return c
}

func (c *Cached) Name() string { return c.Inner.Name() }

func (c *Cached) key(text string, query bool) [32]byte {
	q := "doc"
	if query {
		q = "query"
	}
	return sha256.Sum256([]byte(c.Inner.Name() + "\x00" + q + "\x00" + text))
}

func (c *Cached) Embed(ctx context.Context, texts []string, query bool) ([][]float32, error) {
	out := make([][]float32, len(texts))
	var missing []string
	var at []int
	c.mu.Lock()
	for i, t := range texts {
		if v, ok := c.m[c.key(t, query)]; ok {
			out[i] = v
		} else {
			missing, at = append(missing, t), append(at, i)
		}
	}
	c.mu.Unlock()
	if len(missing) == 0 {
		return out, nil
	}
	got, err := c.Inner.Embed(ctx, missing, query)
	if err != nil {
		return nil, err
	}
	if len(got) != len(missing) {
		return nil, fmt.Errorf("%s returned %d vectors for %d texts", c.Inner.Name(), len(got), len(missing))
	}
	c.mu.Lock()
	for j, i := range at {
		c.m[c.key(missing[j], query)], out[i] = got[j], got[j]
		c.Calls++
	}
	c.mu.Unlock()
	return out, nil
}

// Save writes the cache to Path, through a temporary file so a crash cannot leave half a cache.
func (c *Cached) Save() error {
	if err := os.MkdirAll(filepath.Dir(c.Path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(c.Path), ".embeddings-*")
	if err != nil {
		return err
	}
	c.mu.Lock()
	err = gob.NewEncoder(tmp).Encode(c.m)
	c.mu.Unlock()
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), c.Path)
}
