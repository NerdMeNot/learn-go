package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gohelp/internal/testutil"
)

func docsDir(t *testing.T) string { return testutil.DocsDir(t) }

func TestIndexThenEval(t *testing.T) {
	dir := t.TempDir()
	idx := filepath.Join(dir, "idx.gob")
	cache := filepath.Join(dir, "emb.gob")
	r := gohelp(t, "", nil, "index", "-embedder", "hash", "-index", idx, "-cache", cache, docsDir(t))
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	for _, want := range []string{"indexed 11 pages into 229 chunks (p120, context false) with hash-256, 256 numbers each", "embedded 229 texts, 0 came from the cache", "stored in " + idx} {
		if !strings.Contains(r.out, want) {
			t.Errorf("out lacks %q:\n%s", want, r.out)
		}
	}
	// the second run is paid for by the cache
	r = gohelp(t, "", nil, "index", "-embedder", "hash", "-index", idx, "-cache", cache, "-chunker", "sec", docsDir(t))
	if r.code != 0 || !strings.Contains(r.out, "(sec,") {
		t.Fatalf("exit %d: %s %s", r.code, r.out, r.err)
	}
	r = gohelp(t, "", nil, "index", "-embedder", "hash", "-index", idx, "-cache", cache, "-chunker", "sec", docsDir(t))
	if !strings.Contains(r.out, "embedded 0 texts") {
		t.Errorf("out: %s", r.out)
	}

	r = gohelp(t, "", nil, "eval", "-embedder", "hash", "-index", idx, "-questions", filepath.Join(docsDir(t), "questions.json"))
	if r.code != 0 || !strings.Contains(r.out, "questions: questions.json (52)") || !strings.Contains(r.out, "bm25 ") || !strings.Contains(r.out, "hybrid") {
		t.Errorf("exit %d\n%s\n%s", r.code, r.out, r.err)
	}
	r = gohelp(t, "", nil, "eval", "-embedder", "hash", "-index", idx, "-modes", "bm25,magic", "-questions", filepath.Join(docsDir(t), "questions.json"))
	if r.code != 2 || !strings.Contains(r.err, "unknown search mode") {
		t.Errorf("exit %d: %s", r.code, r.err)
	}
}

func TestEvalRefusesAnEditedQuestionFile(t *testing.T) {
	b, _ := os.ReadFile(filepath.Join(docsDir(t), "questions.json"))
	edited := filepath.Join(t.TempDir(), "questions.json")
	os.WriteFile(edited, []byte(strings.Replace(string(b), "How do I", "How might I", 1)), 0o644)
	r := gohelp(t, "", nil, "eval", "-embedder", "hash", "-questions", edited)
	if r.code != 1 || !strings.Contains(r.err, "has changed since it was frozen") {
		t.Errorf("exit %d: %s", r.code, r.err)
	}
}

func TestTheIndexRemembersWhichModelBuiltIt(t *testing.T) {
	idx := filepath.Join(t.TempDir(), "idx.gob")
	if r := gohelp(t, "", nil, "index", "-embedder", "hash", "-index", idx, "-cache", "", docsDir(t)); r.code != 0 {
		t.Fatal(r.err)
	}
	serve(t, fakeSay("never reached"))
	// the default model is minilm: the files are not there, and even if they were, the index is hash's
	r := gohelp(t, "", nil, "ask", "-no-tools", "-index", idx, "-model-dir", t.TempDir(), "hello")
	if r.code != 1 || !strings.Contains(r.err, "MiniLM") {
		t.Errorf("exit %d: %s", r.code, r.err)
	}
	r = gohelp(t, "", nil, "eval", "-index", idx, "-embedder", "voyage", "-questions", filepath.Join(docsDir(t), "questions.json"))
	if r.code != 1 || !strings.Contains(r.err, "VOYAGE_API_KEY") {
		t.Errorf("exit %d: %s", r.code, r.err)
	}
}

func TestIndexFlagsAreChecked(t *testing.T) {
	r := gohelp(t, "", nil, "index", "-embedder", "hash", "-index", "postgres://root:secret@db/x", docsDir(t))
	if r.code != 1 || !strings.Contains(r.err, "visible to every user") || strings.Contains(r.err+r.out, "secret") {
		t.Errorf("exit %d: %s", r.code, r.err)
	}
	t.Setenv("GOHELP_PG", "")
	r = gohelp(t, "", nil, "index", "-embedder", "hash", "-index", "postgres", docsDir(t))
	if r.code != 1 || !strings.Contains(r.err, "GOHELP_PG") {
		t.Errorf("exit %d: %s", r.code, r.err)
	}
	if r := gohelp(t, "", nil, "index", "-embedder", "hash"); r.code != 2 {
		t.Errorf("exit %d", r.code)
	}
	if r := gohelp(t, "", nil, "index", "-embedder", "hash", t.TempDir()); r.code != 1 || !strings.Contains(r.err, "no .md files") {
		t.Errorf("exit %d: %s", r.code, r.err)
	}
	if r := gohelp(t, "", nil, "index", "-embedder", "nope", docsDir(t)); r.code != 1 || !strings.Contains(r.err, "unknown embedder") {
		t.Errorf("exit %d: %s", r.code, r.err)
	}
}

func TestAskSearchesTheDocs(t *testing.T) {
	idx := filepath.Join(t.TempDir(), "idx.gob")
	if r := gohelp(t, "", nil, "index", "-embedder", "hash", "-index", idx, "-cache", "", docsDir(t)); r.code != 0 {
		t.Fatal(r.err)
	}
	srv := serveScenario(t, "search-docs")
	r := gohelp(t, "", nil, "ask", "-no-tools", "-embedder", "hash", "-index", idx, "how do I use a local copy of a module?")
	if r.code != 0 {
		t.Fatalf("exit %d\nout: %s\nerr: %s", r.code, r.out, r.err)
	}
	if strings.Contains(r.out, "allow?") || !strings.Contains(r.out, "> search_docs") || !strings.Contains(r.out, "replace directive") {
		t.Errorf("out: %s", r.out)
	}
	// What went back to the model is the passages, each with its page.
	reqs := srv.Requests()
	last := string(reqs[len(reqs)-1].Body)
	if !strings.Contains(last, "passage(s) from the documentation") || !strings.Contains(last, ".md") {
		t.Errorf("last request: %.600s", last)
	}
}

// The real model: the numbers the ai-rag page prints. It takes about ten seconds without the race detector and
// minutes with it, so it runs only when asked: GOHELP_REAL_MODEL=1 go test -run RealMiniLM ./cmd/gohelp
// (after scripts/fetch-model.sh).
func TestRealMiniLMNumbers(t *testing.T) {
	if os.Getenv("GOHELP_REAL_MODEL") == "" {
		t.Skip("set GOHELP_REAL_MODEL=1 to run the real model (slow under -race)")
	}
	model := filepath.Join(docsDir(t), "..", ".model")
	if _, err := os.Stat(filepath.Join(model, "model.safetensors")); err != nil {
		t.Skip("no model in .model/: run scripts/fetch-model.sh to include this test")
	}
	idx := filepath.Join(t.TempDir(), "idx.gob")
	if r := gohelp(t, "", nil, "index", "-model-dir", model, "-index", idx, "-cache", "", docsDir(t)); r.code != 0 {
		t.Fatal(r.err)
	}
	r := gohelp(t, "", nil, "eval", "-model-dir", model, "-index", idx, "-questions", filepath.Join(docsDir(t), "questions.json"))
	// ai-rag measured p120/vec on these questions at R@1 0.27, R@5 0.58, MRR 0.410.
	if !strings.Contains(r.out, "vec       0.27  0.58  0.410") {
		t.Errorf("out:\n%s", r.out)
	}
}
