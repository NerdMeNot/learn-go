package pgstore

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"gohelp/internal/rag"
	"gohelp/internal/testutil"
)

// These tests need a PostgreSQL with pgvector: scripts/in-runner-pg.sh step4 go test ./internal/rag/pgstore
// starts one and sets GOHELP_PG. Without it they are skipped (and say so).

var bg = context.Background()

func open(t *testing.T, table string) *Store {
	t.Helper()
	dsn := os.Getenv("GOHELP_PG")
	if dsn == "" {
		t.Skip("GOHELP_PG is not set: no PostgreSQL to test against (scripts/in-runner-pg.sh)")
	}
	s, err := Open(bg, dsn, table)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		s.pool.Exec(bg, "DROP TABLE IF EXISTS "+table+", "+table+"_meta")
		s.Close()
	})
	return s
}

func docs(t *testing.T) []rag.Doc {
	d, err := rag.LoadDocs(testutil.DocsDir(t))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestTheSameAnswersAsTheGoLoop(t *testing.T) {
	pg := open(t, "t_same")
	emb := rag.HashEmbedder{}
	mem := rag.NewMemStore()
	memIx, err := rag.Build(bg, docs(t), emb, mem, rag.BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	pgIx, err := rag.Build(bg, docs(t), emb, pg, rag.BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if pgIx.Meta != memIx.Meta || len(pgIx.Chunks()) != len(memIx.Chunks()) {
		t.Fatalf("meta %+v vs %+v", pgIx.Meta, memIx.Meta)
	}
	qs, _ := rag.LoadQuestions(testutil.DocsDir(t) + "/questions.json")
	same := 0
	for _, q := range qs {
		a, err1 := memIx.Searcher(rag.Vector).Search(bg, q.Q, 5)
		b, err2 := pgIx.Searcher(rag.Vector).Search(bg, q.Q, 5)
		if err1 != nil || err2 != nil {
			t.Fatal(err1, err2)
		}
		ok := len(a) == len(b)
		for i := range a {
			ok = ok && a[i].Chunk == b[i].Chunk
		}
		if ok {
			same++
		}
	}
	// Both are exact cosine search; the only room for a difference is two chunks with the same score,
	// and float32 text round trips (the vector goes through its decimal text form in the SQL).
	if same < len(qs)-2 {
		t.Errorf("same top 5 for %d of %d questions", same, len(qs))
	}
	reopened, err := rag.Open(bg, pg, emb)
	if err != nil || len(reopened.Chunks()) != len(pgIx.Chunks()) {
		t.Fatalf("reopen: %v", err)
	}
	if got := reopened.Chunks()[7]; got != pgIx.Chunks()[7] {
		t.Errorf("a chunk changed on its way through the database: %+v vs %+v", got, pgIx.Chunks()[7])
	}
}

func TestMismatchAndEmpty(t *testing.T) {
	pg := open(t, "t_mismatch")
	if _, _, err := pg.Load(bg); !errors.Is(err, rag.ErrNoIndex) {
		t.Errorf("an empty database: %v", err)
	}
	if _, err := pg.Nearest(bg, []float32{1, 2, 3}, 3); !errors.Is(err, rag.ErrNoIndex) {
		t.Errorf("nearest on nothing: %v", err)
	}
	if _, err := rag.Build(bg, docs(t), rag.HashEmbedder{Dim: 64}, pg, rag.BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := rag.Open(bg, pg, rag.HashEmbedder{}); !errors.Is(err, rag.ErrEmbedderMismatch) {
		t.Errorf("another model: %v", err)
	}
	if _, err := pg.Nearest(bg, make([]float32, 256), 3); !errors.Is(err, rag.ErrEmbedderMismatch) {
		t.Errorf("a query vector of another length must be a mismatch error, not a SQL error: %v", err)
	}
}

// DDL in PostgreSQL is transactional: a reader never sees the table dropped or half filled.
func TestReplaceIsAtomic(t *testing.T) {
	pg := open(t, "t_atomic")
	emb := rag.HashEmbedder{}
	if _, err := rag.Build(bg, docs(t), emb, pg, rag.BuildOptions{Chunker: "p120"}); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	var bad atomic.Int32
	for g := 0; g < 3; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				_, chunks, err := pg.Load(bg)
				if err != nil || len(chunks) == 0 {
					bad.Add(1)
				}
			}
		}()
	}
	for i := 0; i < 4; i++ {
		ch := []string{"sec", "p120"}[i%2]
		if _, err := rag.Build(bg, docs(t), emb, pg, rag.BuildOptions{Chunker: ch}); err != nil {
			t.Fatal(err)
		}
	}
	close(stop)
	wg.Wait()
	if bad.Load() != 0 {
		t.Errorf("%d reads saw no index while it was being replaced", bad.Load())
	}
}

func TestAFailedReplaceLeavesTheOldIndex(t *testing.T) {
	pg := open(t, "t_fail")
	if _, err := rag.Build(bg, docs(t), rag.HashEmbedder{}, pg, rag.BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	_, before, _ := pg.Load(bg)
	// two chunks with the same id: the second insert fails, in the middle of the transaction
	err := pg.Replace(bg, rag.Meta{Embedder: "x", Dim: 2}, []rag.Chunk{{ID: 0}, {ID: 0}}, [][]float32{{1, 0}, {0, 1}})
	if err == nil {
		t.Fatal("duplicate ids were accepted")
	}
	meta, after, err := pg.Load(bg)
	if err != nil || len(after) != len(before) || meta.Embedder != "hash-256" {
		t.Errorf("the old index was damaged by the failed replace: %v %+v %d chunks", err, meta, len(after))
	}
}

func TestNamesAndSecrets(t *testing.T) {
	for _, bad := range []string{"", "a b", "x;drop table y", "1abc", "a-b", strings.Repeat("a", 41), "t\"x"} {
		if identifier(bad) {
			t.Errorf("%q accepted as a table name", bad)
		}
	}
	if !identifier("gohelp_chunks") || !identifier("T1") {
		t.Error("plain names refused")
	}
	// A connection string that does not parse must not be echoed back: it may hold a password.
	_, err := Open(bg, "postgres://root:hunter2@host:notaport/db", "")
	if err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("err = %v", err)
	}
	if got := Literal([]float32{0.5, -1, 2}); got != "[0.5,-1,2]" {
		t.Errorf("Literal = %s", got)
	}
}
