// Updating from a struct that only has some fields filled in writes the rest as zero values.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"
)

type User struct {
	ID     int64  `bun:",pk,autoincrement"`
	Name   string `bun:",notnull"`
	Email  string `bun:",notnull"`
	Active bool
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func show(ctx context.Context, db *bun.DB, label string) error {
	u := new(User)
	if err := db.NewSelect().Model(u).Where("id = 1").Scan(ctx); err != nil {
		return err
	}
	fmt.Printf("%-26s %+v\n", label, *u)
	return nil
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
	if _, err := db.NewCreateTable().Model((*User)(nil)).Exec(ctx); err != nil {
		return err
	}
	alice := &User{Name: "Alice", Email: "alice@example.com", Active: true}
	if _, err := db.NewInsert().Model(alice).Exec(ctx); err != nil {
		return err
	}
	if err := show(ctx, db, "to start with:"); err != nil {
		return err
	}

	// "Deactivate user 1": all we have is the ID and the new value.
	patch := &User{ID: 1, Active: false}
	q := db.NewUpdate().Model(patch).WherePK()
	fmt.Println(q.String())
	if _, err := q.Exec(ctx); err != nil {
		return err
	}
	if err := show(ctx, db, "after the struct update:"); err != nil {
		return err
	}

	// Put it back, then name the column.
	if _, err := db.NewUpdate().Model(alice).WherePK().Exec(ctx); err != nil {
		return err
	}
	patch = &User{ID: 1, Active: false}
	if _, err := db.NewUpdate().Model(patch).Column("active").WherePK().Exec(ctx); err != nil {
		return err
	}
	if err := show(ctx, db, "after Column(\"active\"):"); err != nil {
		return err
	}

	// And once more with OmitZero, which skips every field that is still zero.
	if _, err := db.NewUpdate().Model(alice).WherePK().Exec(ctx); err != nil {
		return err
	}
	patch = &User{ID: 1, Name: "Alicia"}
	q = db.NewUpdate().Model(patch).OmitZero().WherePK()
	fmt.Println(q.String())
	if _, err := q.Exec(ctx); err != nil {
		return err
	}
	return show(ctx, db, "after OmitZero:")
}
