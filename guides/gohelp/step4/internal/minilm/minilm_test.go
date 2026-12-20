package minilm

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// Needs the weights (scripts/fetch-model.sh); skipped without them.
func TestEmbedder(t *testing.T) {
	dir := filepath.Join("..", "..", "..", ".model")
	if _, err := os.Stat(filepath.Join(dir, "model.safetensors")); err != nil {
		t.Skip("no weights in .model/")
	}
	e, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	v, err := e.Embed(context.Background(), []string{
		"The weather is lovely today.", "It's so sunny outside!", "He drove to the stadium."}, false)
	if err != nil || len(v) != 3 || len(v[0]) != Dim {
		t.Fatalf("err=%v", err)
	}
	dot := func(a, b []float32) float64 {
		var s float64
		for i := range a {
			s += float64(a[i]) * float64(b[i])
		}
		return s
	}
	if n := dot(v[0], v[0]); math.Abs(n-1) > 1e-3 {
		t.Errorf("length² = %f, the model hands back unit vectors", n)
	}
	if dot(v[0], v[1]) <= dot(v[0], v[2]) {
		t.Errorf("sunny/lovely %.3f should be closer than stadium %.3f", dot(v[0], v[1]), dot(v[0], v[2]))
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := e.Embed(ctx, []string{"x"}, false); err == nil {
		t.Error("a cancelled context was ignored")
	}
	if _, err := LoadDir(t.TempDir()); err == nil {
		t.Error("an empty folder loaded")
	}
}
