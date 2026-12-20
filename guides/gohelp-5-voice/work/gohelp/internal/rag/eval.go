package rag

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Question is one line of the evaluation set: a question, and the sentence (or sentences)
// in the docs that answer it. A chunk is a hit if it contains one of those sentences.
type Question struct {
	ID      string   `json:"id"`
	Q       string   `json:"q"`
	Answers []string `json:"answers"`
}

// Frozen holds the SHA-256 of each question file, written down before any search was run on it.
// questions.json is the set the setups were tuned on; questions-test.json was written afterwards
// and is only for one final look.
var Frozen = map[string]string{
	"questions.json":      "5aa584ca1214a3239f18c1e9af0b399d46f8028375c0d572fae05efb4defe921",
	"questions-test.json": "2b7c2355903288e99b0098a2f6c04e1447e7ef2c4a86e22f5575ea17f2166348",
}

// LoadQuestions reads the set and refuses to run if the file is not the one that was frozen.
func LoadQuestions(path string) ([]Question, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	wantSHA, ok := Frozen[filepath.Base(path)]
	if !ok {
		return nil, fmt.Errorf("%s is not a frozen question set", path)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(b)); got != wantSHA {
		return nil, fmt.Errorf("%s has changed since it was frozen:\n  want sha256 %s\n  have sha256 %s", path, wantSHA, got)
	}
	var qs []Question
	if err := json.Unmarshal(b, &qs); err != nil {
		return nil, err
	}
	return qs, nil
}

func (q Question) IsHit(c Chunk) bool {
	for _, a := range q.Answers {
		if strings.Contains(c.Text, Squash(a)) {
			return true
		}
	}
	return false
}

// Result is what one setup scored.
type Result struct {
	Name  string
	Ranks []int // per question: place of the first hit within the top Depth, 0 if none
	Cost  []int // per question: words in the results up to and including that first hit, 0 if none
	// WordsAt5 is how many words the top 5 chunks add up to, averaged over questions: the
	// size of the context you would hand to a model.
	WordsAt5 float64
}

const Depth = 10

// Evaluate asks every question and records where the first chunk containing an answer came out. chunks is
// indexed by Chunk.ID: it must be the chunks the searcher searches.
func Evaluate(ctx context.Context, name string, qs []Question, chunks []Chunk, s Searcher) (Result, error) {
	r := Result{Name: name}
	var words float64
	for _, q := range qs {
		hits, err := s.Search(ctx, q.Q, Depth)
		if err != nil {
			return r, fmt.Errorf("%s: %w", q.ID, err)
		}
		rank, cost, run := 0, 0, 0
		for i, h := range hits {
			run += chunks[h.Chunk].Words()
			if rank == 0 && q.IsHit(chunks[h.Chunk]) {
				rank, cost = i+1, run
			}
			if i < 5 {
				words += float64(chunks[h.Chunk].Words())
			}
		}
		r.Ranks = append(r.Ranks, rank)
		r.Cost = append(r.Cost, cost)
	}
	if len(qs) > 0 {
		r.WordsAt5 = words / float64(len(qs))
	}
	return r, nil
}

// RecallAt is the share of questions whose answer was in the top k.
func (r Result) RecallAt(k int) float64 {
	n := 0
	for _, rank := range r.Ranks {
		if rank > 0 && rank <= k {
			n++
		}
	}
	return ratio(n, len(r.Ranks))
}

// RecallWithin is the share of questions whose answer turned up before the results had added up
// to more than budget words. It is the fair way to compare chunk sizes: a chunk as big as a
// whole document always contains the answer, and nobody can hand that to a model.
func (r Result) RecallWithin(budget int) float64 {
	n := 0
	for _, c := range r.Cost {
		if c > 0 && c <= budget {
			n++
		}
	}
	return ratio(n, len(r.Cost))
}

// MRR is the mean of 1/rank of the first hit (0 when there was none in the top 10).
func (r Result) MRR() float64 {
	var s float64
	for _, rank := range r.Ranks {
		if rank > 0 {
			s += 1 / float64(rank)
		}
	}
	if len(r.Ranks) == 0 {
		return 0
	}
	return s / float64(len(r.Ranks))
}

// Better says whether rank a is a better result than rank b (0 means not found, the worst).
func Better(a, b int) bool {
	if a == 0 {
		return false
	}
	return b == 0 || a < b
}

func ratio(n, of int) float64 {
	if of == 0 {
		return 0
	}
	return float64(n) / float64(of)
}
