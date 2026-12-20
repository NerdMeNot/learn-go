// Package minilm runs sentence-transformers/all-MiniLM-L6-v2 (Apache-2.0), a small BERT that
// turns a piece of text into 384 numbers, in plain Go: no cgo, no Python, no runtime library.
package minilm

import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
)

const (
	hidden = 384
	heads  = 12
	inter  = 1536
	layers = 6
	// MaxTokens is the model's own limit (sentence_bert_config.json): longer text is cut off.
	MaxTokens = 256
	Dim       = hidden
)

type linear struct{ w, b []float32 } // w is [out][in]

type layer struct {
	q, k, v, o linear
	ln1        norm1
	up, down   linear
	ln2        norm1
}

type norm1 struct{ g, b []float32 }

type Model struct {
	tok            *Tokenizer
	word, pos, typ []float32
	embLN          norm1
	layers         [layers]layer
}

// Load reads the weights and the vocabulary.
func Load(weightsPath, vocabPath string) (*Model, error) {
	tok, err := LoadTokenizer(vocabPath)
	if err != nil {
		return nil, err
	}
	ts, err := readSafetensors(weightsPath)
	if err != nil {
		return nil, err
	}
	m := &Model{tok: tok}
	var firstErr error
	get := func(name string, shape ...int) []float32 {
		v, err := ts.get(name, shape...)
		if err != nil && firstErr == nil {
			firstErr = err
		}
		return v
	}
	lin := func(prefix string, out, in int) linear {
		return linear{get(prefix+".weight", out, in), get(prefix+".bias", out)}
	}
	ln := func(prefix string) norm1 {
		return norm1{get(prefix+".weight", hidden), get(prefix+".bias", hidden)}
	}
	m.word = get("embeddings.word_embeddings.weight", 30522, hidden)
	m.pos = get("embeddings.position_embeddings.weight", 512, hidden)
	m.typ = get("embeddings.token_type_embeddings.weight", 2, hidden)
	m.embLN = ln("embeddings.LayerNorm")
	for i := range m.layers {
		p := fmt.Sprintf("encoder.layer.%d.", i)
		m.layers[i] = layer{
			q:    lin(p+"attention.self.query", hidden, hidden),
			k:    lin(p+"attention.self.key", hidden, hidden),
			v:    lin(p+"attention.self.value", hidden, hidden),
			o:    lin(p+"attention.output.dense", hidden, hidden),
			ln1:  ln(p + "attention.output.LayerNorm"),
			up:   lin(p+"intermediate.dense", inter, hidden),
			down: lin(p+"output.dense", hidden, inter),
			ln2:  ln(p + "output.LayerNorm"),
		}
	}
	return m, firstErr
}

// Tokens says how many tokens text is, before the model's cut-off.
func (m *Model) Tokens(text string) int { return m.tok.Count(text) }

// Embed turns text into a unit-length vector of 384 numbers.
func (m *Model) Embed(text string) []float32 {
	ids := m.tok.Encode(text, MaxTokens)
	n := len(ids)
	x := make([]float32, n*hidden)
	for t, id := range ids {
		row := x[t*hidden : (t+1)*hidden]
		for i := range row {
			row[i] = m.word[id*hidden+i] + m.pos[t*hidden+i] + m.typ[i] // token type 0
		}
	}
	layerNorm(x, n, m.embLN)

	for li := range m.layers {
		l := &m.layers[li]
		q, k, v := apply(x, n, hidden, l.q), apply(x, n, hidden, l.k), apply(x, n, hidden, l.v)
		ctx := attention(q, k, v, n)
		a := apply(ctx, n, hidden, l.o)
		for i := range a {
			a[i] += x[i]
		}
		layerNorm(a, n, l.ln1)
		h := apply(a, n, hidden, l.up)
		for i, z := range h {
			h[i] = float32(0.5 * float64(z) * (1 + math.Erf(float64(z)/math.Sqrt2))) // GELU
		}
		o := apply(h, n, inter, l.down)
		for i := range o {
			o[i] += a[i]
		}
		layerNorm(o, n, l.ln2)
		x = o
	}

	// mean of the token vectors, then scaled to length 1
	out := make([]float32, hidden)
	for t := 0; t < n; t++ {
		for i := 0; i < hidden; i++ {
			out[i] += x[t*hidden+i] / float32(n)
		}
	}
	var s float64
	for _, v := range out {
		s += float64(v) * float64(v)
	}
	inv := float32(1 / math.Sqrt(s))
	for i := range out {
		out[i] *= inv
	}
	return out
}

// apply computes x·Wᵀ + b for n rows. It works on 4 rows of x and 2 rows of W at a time, so
// every number loaded from memory is used several times, and hands blocks of W's rows to
// one worker per CPU.
func apply(x []float32, n, in int, l linear) []float32 {
	out := len(l.b)
	y := make([]float32, n*out)
	const block = 16
	var next atomic.Int64
	var wg sync.WaitGroup
	for w := 0; w < runtime.NumCPU(); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				o0 := int(next.Add(1)-1) * block
				if o0 >= out {
					return
				}
				for o := o0; o < min(o0+block, out); o += 2 {
					w0, w1 := l.w[o*in:(o+1)*in], l.w[(o+1)*in:(o+2)*in]
					t := 0
					for ; t+4 <= n; t += 4 {
						x0, x1, x2, x3 := x[t*in:(t+1)*in], x[(t+1)*in:(t+2)*in], x[(t+2)*in:(t+3)*in], x[(t+3)*in:(t+4)*in]
						var a0, a1, b0, b1, c0, c1, d0, d1 float32
						for i := range w0 {
							p, q := w0[i], w1[i]
							a0 += x0[i] * p
							a1 += x0[i] * q
							b0 += x1[i] * p
							b1 += x1[i] * q
							c0 += x2[i] * p
							c1 += x2[i] * q
							d0 += x3[i] * p
							d1 += x3[i] * q
						}
						y[t*out+o], y[t*out+o+1] = a0+l.b[o], a1+l.b[o+1]
						y[(t+1)*out+o], y[(t+1)*out+o+1] = b0+l.b[o], b1+l.b[o+1]
						y[(t+2)*out+o], y[(t+2)*out+o+1] = c0+l.b[o], c1+l.b[o+1]
						y[(t+3)*out+o], y[(t+3)*out+o+1] = d0+l.b[o], d1+l.b[o+1]
					}
					for ; t < n; t++ {
						xr := x[t*in : (t+1)*in]
						y[t*out+o] = dot(xr, w0) + l.b[o]
						y[t*out+o+1] = dot(xr, w1) + l.b[o+1]
					}
				}
			}
		}()
	}
	wg.Wait()
	return y
}

func dot(a, b []float32) float32 {
	var s0, s1, s2, s3 float32
	b = b[:len(a)]
	i := 0
	for ; i+4 <= len(a); i += 4 {
		s0 += a[i] * b[i]
		s1 += a[i+1] * b[i+1]
		s2 += a[i+2] * b[i+2]
		s3 += a[i+3] * b[i+3]
	}
	for ; i < len(a); i++ {
		s0 += a[i] * b[i]
	}
	return s0 + s1 + s2 + s3
}

// attention: every token looks at every token, in 12 heads of 32 numbers each.
func attention(q, k, v []float32, n int) []float32 {
	const hd = hidden / heads
	ctx := make([]float32, n*hidden)
	scale := float32(1 / math.Sqrt(hd))
	var wg sync.WaitGroup
	for h := 0; h < heads; h++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			scores := make([]float32, n)
			for t := 0; t < n; t++ {
				qv := q[t*hidden+h*hd : t*hidden+(h+1)*hd]
				maxv := float32(math.Inf(-1))
				for u := 0; u < n; u++ {
					s := dot(qv, k[u*hidden+h*hd:u*hidden+(h+1)*hd]) * scale
					scores[u] = s
					if s > maxv {
						maxv = s
					}
				}
				var sum float32
				for u := range scores {
					scores[u] = float32(math.Exp(float64(scores[u] - maxv)))
					sum += scores[u]
				}
				dst := ctx[t*hidden+h*hd : t*hidden+(h+1)*hd]
				for u := 0; u < n; u++ {
					p := scores[u] / sum
					vv := v[u*hidden+h*hd : u*hidden+(h+1)*hd]
					for i := range dst {
						dst[i] += p * vv[i]
					}
				}
			}
		}()
	}
	wg.Wait()
	return ctx
}

func layerNorm(x []float32, n int, p norm1) {
	for t := 0; t < n; t++ {
		row := x[t*hidden : (t+1)*hidden]
		var mean, vr float64
		for _, v := range row {
			mean += float64(v)
		}
		mean /= hidden
		for _, v := range row {
			d := float64(v) - mean
			vr += d * d
		}
		inv := 1 / math.Sqrt(vr/hidden+1e-12)
		for i, v := range row {
			row[i] = float32((float64(v)-mean)*inv)*p.g[i] + p.b[i]
		}
	}
}
