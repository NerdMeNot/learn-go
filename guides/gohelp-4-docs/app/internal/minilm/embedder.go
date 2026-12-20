package minilm

import (
	"context"
	"fmt"
	"path/filepath"
)

// Embedder is the model as a rag.Embedder (structurally: this package does not import rag). It has no
// separate mode for queries and documents.
type Embedder struct{ M *Model }

func (Embedder) Name() string { return "all-MiniLM-L6-v2" }

// Embed embeds the texts one after another, checking ctx between them. A text longer than MaxTokens is cut
// off by the model, silently: chunk accordingly.
func (e Embedder) Embed(ctx context.Context, texts []string, query bool) ([][]float32, error) {
	out := make([][]float32, len(texts))
	for i, t := range texts {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		out[i] = e.M.Embed(t)
	}
	return out, nil
}

// LoadDir loads model.safetensors and vocab.txt from dir (see scripts/fetch-model.sh).
func LoadDir(dir string) (Embedder, error) {
	m, err := Load(filepath.Join(dir, "model.safetensors"), filepath.Join(dir, "vocab.txt"))
	if err != nil {
		return Embedder{}, fmt.Errorf("loading the MiniLM model from %s: %w (scripts/fetch-model.sh downloads it)", dir, err)
	}
	return Embedder{m}, nil
}
