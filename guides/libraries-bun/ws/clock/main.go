// A zero time.Time is stored as year 1 unless the field says nullzero.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"
)

type Trial struct {
	ID      int64 `bun:",pk,autoincrement"`
	Email   string
	EndedAt time.Time
	Left    time.Time `bun:",nullzero"`
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()
	dir, err := os.MkdirTemp("", "bun")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	sqldb, err := sql.Open(sqliteshim.ShimName, filepath.Join(dir, "app.db"))
	if err != nil {
		return err
	}
	defer sqldb.Close()
	db := bun.NewDB(sqldb, sqlitedialect.New())
	if _, err := db.NewCreateTable().Model((*Trial)(nil)).Exec(ctx); err != nil {
		return err
	}
	t := &Trial{Email: "alice@example.com"}
	q := db.NewInsert().Model(t)
	fmt.Println(q.String())
	if _, err := q.Exec(ctx); err != nil {
		return err
	}
	var ended, left sql.NullString
	err = sqldb.QueryRow("SELECT ended_at, `left` FROM trials").Scan(&ended, &left)
	if err != nil {
		return err
	}
	fmt.Printf("ended_at: %q valid=%v\n", ended.String, ended.Valid)
	fmt.Printf("left:     %q valid=%v\n", left.String, left.Valid)

	var noEnd, noLeft int
	if err := sqldb.QueryRow("SELECT COUNT(*) FROM trials WHERE ended_at IS NULL").Scan(&noEnd); err != nil {
		return err
	}
	if err := sqldb.QueryRow("SELECT COUNT(*) FROM trials WHERE `left` IS NULL").Scan(&noLeft); err != nil {
		return err
	}
	fmt.Println("rows where ended_at IS NULL:", noEnd)
	fmt.Println("rows where left IS NULL:    ", noLeft)

	var back Trial
	if err := db.NewSelect().Model(&back).Scan(ctx); err != nil {
		return err
	}
	fmt.Println("EndedAt.IsZero():", back.EndedAt.IsZero(), " Left.IsZero():", back.Left.IsZero())
	return nil
}
