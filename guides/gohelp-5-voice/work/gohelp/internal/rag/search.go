package rag

import (
	"context"
	"math"
	"sort"
	"strings"
	"unicode"
)

// Hit is one search result: a chunk's ID and its score (bigger is better).
type Hit struct {
	Chunk int
	Score float64
}

// A Searcher answers a question with chunks, best first.
type Searcher interface {
	Search(ctx context.Context, query string, k int) ([]Hit, error)
}

func topK(scores []float64, k int) []Hit {
	hits := make([]Hit, 0, len(scores))
	for i, s := range scores {
		hits = append(hits, Hit{i, s})
	}
	sort.SliceStable(hits, func(a, b int) bool { return hits[a].Score > hits[b].Score })
	return hits[:min(max(k, 0), len(hits))]
}

// ---- keyword search: BM25 ----

// BM25 is the classic keyword score: a chunk gets points for each query word it contains, more for rare
// words, with diminishing returns for repeats and a penalty for long chunks.
// https://en.wikipedia.org/wiki/Okapi_BM25
type BM25 struct {
	docs  []map[string]int
	lens  []float64
	avg   float64
	df    map[string]int
	opts  Tokens
	k1, b float64
	nDocs float64
}

// Tokens says how text is cut into words.
type Tokens struct {
	Stem     bool // crude suffix stripping: "directives" -> "directiv"
	StopWord bool // drop "the", "a", "how", "do" ...
}

var stop = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a an and are as at be but by can do does for from how i if in is it its my of on or so
		that the their there they this to was we what when where which who why will with you your me not no
		should would could`) {
		stop[w] = true
	}
}

func (o Tokens) Split(text string) []string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	out := words[:0]
	for _, w := range words {
		if o.StopWord && stop[w] {
			continue
		}
		if o.Stem {
			w = stem(w)
		}
		out = append(out, w)
	}
	return out
}

func stem(w string) string {
	for _, suf := range []string{"ing", "ed", "es", "s"} {
		if len(w) > len(suf)+3 && strings.HasSuffix(w, suf) {
			return w[:len(w)-len(suf)]
		}
	}
	return w
}

func NewBM25(texts []string, opts Tokens) *BM25 {
	b := &BM25{df: map[string]int{}, opts: opts, k1: 1.2, b: 0.75, nDocs: float64(len(texts))}
	for _, t := range texts {
		tf := map[string]int{}
		words := opts.Split(t)
		for _, w := range words {
			tf[w]++
		}
		for w := range tf {
			b.df[w]++
		}
		b.docs = append(b.docs, tf)
		b.lens = append(b.lens, float64(len(words)))
		b.avg += float64(len(words))
	}
	if b.nDocs > 0 {
		b.avg /= b.nDocs
	}
	return b
}

func (b *BM25) Search(ctx context.Context, query string, k int) ([]Hit, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	scores := make([]float64, len(b.docs))
	for _, w := range b.opts.Split(query) {
		df := float64(b.df[w])
		if df == 0 {
			continue
		}
		idf := math.Log(1 + (b.nDocs-df+0.5)/(df+0.5))
		for i, tf := range b.docs {
			f := float64(tf[w])
			if f == 0 {
				continue
			}
			scores[i] += idf * f * (b.k1 + 1) / (f + b.k1*(1-b.b+b.b*b.lens[i]/b.avg))
		}
	}
	hits := topK(scores, k)
	for len(hits) > 0 && hits[len(hits)-1].Score == 0 { // a chunk with no query word is not a result
		hits = hits[:len(hits)-1]
	}
	return hits, nil
}

// ---- vector search ----

// Vectors searches by comparing the question's vector with every chunk's vector: a loop, which is all a few
// thousand chunks need. Vecs[i] belongs to chunk i.
type Vectors struct {
	Vecs [][]float32
	Emb  Embedder
}

func (v *Vectors) Search(ctx context.Context, query string, k int) ([]Hit, error) {
	q, err := v.Emb.Embed(ctx, []string{query}, true)
	if err != nil {
		return nil, err
	}
	if len(q) != 1 {
		return nil, errBadEmbedding(v.Emb.Name(), len(q))
	}
	scores := make([]float64, len(v.Vecs))
	for i, d := range v.Vecs {
		if len(d) != len(q[0]) {
			return nil, errDimension(v.Emb.Name(), len(q[0]), len(d))
		}
		scores[i] = Dot(q[0], d)
	}
	return topK(scores, k), nil
}

// ---- both at once: reciprocal rank fusion ----

// Fuse merges result lists by rank alone, so scores that mean different things (BM25 points, cosines) never
// have to be compared: each list gives 1/(60+rank) to its chunks, and the sums win. 60 is the constant from
// the paper (Cormack, Clarke and Buettcher, 2009). If one list fails the search fails: half an answer that
// looks whole is worse than an error.
type Fuse struct{ Lists []Searcher }

func (f Fuse) Search(ctx context.Context, query string, k int) ([]Hit, error) {
	score := map[int]float64{}
	for _, s := range f.Lists {
		hits, err := s.Search(ctx, query, 50)
		if err != nil {
			return nil, err
		}
		for rank, h := range hits {
			score[h.Chunk] += 1 / float64(60+rank+1)
		}
	}
	var hits []Hit
	for c, s := range score {
		hits = append(hits, Hit{c, s})
	}
	sort.Slice(hits, func(a, b int) bool {
		if hits[a].Score != hits[b].Score {
			return hits[a].Score > hits[b].Score
		}
		return hits[a].Chunk < hits[b].Chunk
	})
	return hits[:min(max(k, 0), len(hits))], nil
}
