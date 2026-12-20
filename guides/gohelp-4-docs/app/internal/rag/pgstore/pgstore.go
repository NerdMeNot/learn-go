// Package pgstore keeps a rag index in PostgreSQL with the pgvector extension.
//
// The chunks and their vectors live in one table; a search is `ORDER BY embedding <=> $1 LIMIT k`, with <=>
// pgvector's cosine distance. Replace drops, creates and fills the table inside ONE transaction, which
// PostgreSQL allows for DDL, so readers see the old index or the new one and never an empty or half-filled
// table. The connection string comes from the caller; the command line gets it from GOHELP_PG, never from an
// argument (an argument is visible to every user in `ps`).
package pgstore

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"gohelp/internal/rag"
)

// Store is a rag.Store in PostgreSQL.
type Store struct {
	pool  *pgxpool.Pool
	table string
}

var _ rag.Store = (*Store)(nil)

// Open connects, makes sure the vector extension exists, and returns the store. table names the table
// pair (table and table_meta); it is checked to be a plain identifier.
func Open(ctx context.Context, dsn, table string) (*Store, error) {
	if table == "" {
		table = "gohelp_chunks"
	}
	if !identifier(table) {
		return nil, fmt.Errorf("%q is not a plain table name", table)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, errors.New("pgstore: the connection string is not valid") // the DSN may hold a password: do not echo it
	}
	if _, err := pool.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS vector`); err != nil {
		pool.Close()
		return nil, fmt.Errorf("pgstore: the vector extension is not available: %w (is pgvector installed, and may this role create extensions?)", scrubDSN(err, dsn))
	}
	return &Store{pool, table}, nil
}

func identifier(s string) bool {
	if s == "" || len(s) > 40 {
		return false
	}
	for i, r := range s {
		ok := r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (i > 0 && r >= '0' && r <= '9')
		if !ok {
			return false
		}
	}
	return true
}

func scrubDSN(err error, dsn string) error {
	if dsn != "" && strings.Contains(err.Error(), dsn) {
		return errors.New("(details withheld: they contained the connection string)")
	}
	return err
}

func (s *Store) Close() error { s.pool.Close(); return nil }

// Literal writes a vector the way pgvector reads it: [0.1,0.2,...]
func Literal(v []float32) string {
	parts := make([]string, len(v))
	for i, x := range v {
		parts[i] = fmt.Sprint(x)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func (s *Store) Replace(ctx context.Context, meta rag.Meta, chunks []rag.Chunk, vecs [][]float32) error {
	if len(chunks) != len(vecs) || len(chunks) == 0 {
		return fmt.Errorf("pgstore: %d chunks and %d vectors", len(chunks), len(vecs))
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // does nothing after Commit
	// A table name cannot be a parameter, which is why it was checked to be a plain identifier.
	stmts := []string{
		fmt.Sprintf(`DROP TABLE IF EXISTS %s`, s.table),
		fmt.Sprintf(`DROP TABLE IF EXISTS %s_meta`, s.table),
		fmt.Sprintf(`CREATE TABLE %s (id int PRIMARY KEY, doc text NOT NULL, title text NOT NULL, heading text NOT NULL, body text NOT NULL, embedding vector(%d) NOT NULL)`, s.table, meta.Dim),
		fmt.Sprintf(`CREATE TABLE %s_meta (embedder text NOT NULL, dim int NOT NULL, chunker text NOT NULL, context bool NOT NULL, docs int NOT NULL)`, s.table),
	}
	for _, q := range stmts {
		if _, err := tx.Exec(ctx, q); err != nil {
			return fmt.Errorf("pgstore: %w", err)
		}
	}
	batch := &pgx.Batch{}
	for i, c := range chunks {
		batch.Queue(fmt.Sprintf(`INSERT INTO %s VALUES ($1, $2, $3, $4, $5, $6::vector)`, s.table), c.ID, c.Doc, c.Title, c.Heading, c.Text, Literal(vecs[i]))
	}
	batch.Queue(fmt.Sprintf(`INSERT INTO %s_meta VALUES ($1, $2, $3, $4, $5)`, s.table), meta.Embedder, meta.Dim, meta.Chunker, meta.Context, meta.Docs)
	br := tx.SendBatch(ctx, batch)
	for i := 0; i < batch.Len(); i++ {
		if _, err := br.Exec(); err != nil {
			br.Close()
			return fmt.Errorf("pgstore: inserting row %d: %w", i, err)
		}
	}
	if err := br.Close(); err != nil {
		return err
	}
	// The index is for the day the table is big. With a few hundred rows the planner prefers a sequential scan
	// and the index just sits there; it is built so the table is ready for more.
	if _, err := tx.Exec(ctx, fmt.Sprintf(`CREATE INDEX %s_embedding ON %s USING hnsw (embedding vector_cosine_ops)`, s.table, s.table)); err != nil {
		return fmt.Errorf("pgstore: %w", err)
	}
	return tx.Commit(ctx)
}

func (s *Store) Load(ctx context.Context) (rag.Meta, []rag.Chunk, error) {
	var m rag.Meta
	err := s.pool.QueryRow(ctx, fmt.Sprintf(`SELECT embedder, dim, chunker, context, docs FROM %s_meta`, s.table)).
		Scan(&m.Embedder, &m.Dim, &m.Chunker, &m.Context, &m.Docs)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || undefinedTable(err) {
			return m, nil, rag.ErrNoIndex
		}
		return m, nil, err
	}
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`SELECT id, doc, title, heading, body FROM %s ORDER BY id`, s.table))
	if err != nil {
		return m, nil, err
	}
	defer rows.Close()
	var chunks []rag.Chunk
	for rows.Next() {
		var c rag.Chunk
		if err := rows.Scan(&c.ID, &c.Doc, &c.Title, &c.Heading, &c.Text); err != nil {
			return m, nil, err
		}
		chunks = append(chunks, c)
	}
	return m, chunks, rows.Err()
}

func undefinedTable(err error) bool {
	return strings.Contains(err.Error(), "does not exist") // SQLSTATE 42P01
}

func (s *Store) Nearest(ctx context.Context, q []float32, k int) ([]rag.Hit, error) {
	rows, err := s.pool.Query(ctx,
		fmt.Sprintf(`SELECT id, 1 - (embedding <=> $1::vector) FROM %s ORDER BY embedding <=> $1::vector LIMIT $2`, s.table),
		Literal(q), k)
	if err != nil {
		if strings.Contains(err.Error(), "different vector dimensions") {
			return nil, fmt.Errorf("%w: %v", rag.ErrEmbedderMismatch, err)
		}
		if undefinedTable(err) {
			return nil, rag.ErrNoIndex
		}
		return nil, err
	}
	defer rows.Close()
	var hits []rag.Hit
	for rows.Next() {
		var h rag.Hit
		if err := rows.Scan(&h.Chunk, &h.Score); err != nil {
			return nil, err
		}
		hits = append(hits, h)
	}
	if err := rows.Err(); err != nil {
		if strings.Contains(err.Error(), "different vector dimensions") {
			return nil, fmt.Errorf("%w: %v", rag.ErrEmbedderMismatch, err)
		}
		return nil, err
	}
	return hits, nil
}
