package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"
)

// DB is a fake database with the three properties that matter here: it counts
// every query, it gets slower the more queries are running, and past its
// connection limit it refuses new ones, as a real server does.
type DB struct {
	limit   int           // queries that may run at once
	idle    time.Duration // how long a query takes on an idle database
	perConn time.Duration // added for each other query already running

	mu       sync.Mutex
	rows     map[int]Product
	slow     map[int]time.Duration // extra time for one product's query
	failNext map[int]error         // the next query for a product fails with this
	down     error                 // every query fails with this
	running  map[int]int           // queries running, per product
	inFlight int
	finished int // queries that have returned, ever

	queries, refused, peak int
	slowest                time.Duration
}

type Product struct {
	ID     int
	Name   string
	Price  int       // cents
	ReadAt time.Time // when the database read it (on the scenario's clock)
}

var ErrTooManyConns = errors.New("too many connections")

// NewDB makes a database holding products 1 to n.
func NewDB(n int) *DB {
	db := &DB{
		limit: 100, idle: 50 * time.Millisecond, perConn: time.Millisecond,
		rows: map[int]Product{}, slow: map[int]time.Duration{},
		failNext: map[int]error{}, running: map[int]int{},
	}
	for id := 1; id <= n; id++ {
		db.rows[id] = Product{ID: id, Name: fmt.Sprintf("Product %d", id), Price: 1999}
	}
	return db
}

// Product is the query every page makes: SELECT ... FROM products WHERE id = $1.
func (db *DB) Product(ctx context.Context, id int) (Product, error) {
	db.mu.Lock()
	db.queries++
	if db.inFlight == db.limit {
		db.refused++
		db.mu.Unlock()
		return Product{}, ErrTooManyConns
	}
	db.inFlight++
	db.running[id]++
	db.peak = max(db.peak, db.inFlight)
	wait := db.idle + time.Duration(db.inFlight-1)*db.perConn + db.slow[id]
	db.slowest = max(db.slowest, wait)
	db.mu.Unlock()

	defer func() {
		db.mu.Lock()
		db.inFlight--
		db.running[id]--
		db.finished++
		db.mu.Unlock()
	}()

	t := time.NewTimer(wait)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return Product{}, ctx.Err()
	case <-t.C:
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if err := db.failNext[id]; err != nil {
		delete(db.failNext, id)
		return Product{}, err
	}
	if db.down != nil {
		return Product{}, db.down
	}
	p, ok := db.rows[id]
	if !ok {
		return Product{}, sql.ErrNoRows
	}
	p.ReadAt = clock.Now()
	return p, nil
}

// Running reports whether a query for product id is running now.
func (db *DB) Running(id int) bool {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.running[id] > 0
}

// Finished counts the queries that have returned since the database started.
func (db *DB) Finished() int {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.finished
}

// Set changes a row, as another service writing to the table would.
func (db *DB) Set(p Product) {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.rows[p.ID] = p
}

func (db *DB) SlowFor(id int, d time.Duration) { db.mu.Lock(); db.slow[id] = d; db.mu.Unlock() }
func (db *DB) FailNext(id int, err error)      { db.mu.Lock(); db.failNext[id] = err; db.mu.Unlock() }
func (db *DB) Down(err error)                  { db.mu.Lock(); db.down = err; db.mu.Unlock() }

// Counts returns what the database saw since the last call, then starts counting again.
func (db *DB) Counts() (queries, refused, peak int, slowest time.Duration) {
	db.mu.Lock()
	defer db.mu.Unlock()
	queries, refused, peak, slowest = db.queries, db.refused, db.peak, db.slowest
	db.queries, db.refused, db.peak, db.slowest = 0, 0, 0, 0
	return
}

// Stats is Counts as a line of text.
func (db *DB) Stats() string {
	queries, refused, peak, slowest := db.Counts()
	s := fmt.Sprintf("database: %d %s", queries, plural(queries, "query", "queries"))
	if refused > 0 {
		s += fmt.Sprintf(", %d refused", refused)
	}
	if peak > 0 {
		s += fmt.Sprintf(", at most %d at once", peak)
	}
	if peak > 1 {
		s += fmt.Sprintf(", slowest %v", slowest)
	}
	return s
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
