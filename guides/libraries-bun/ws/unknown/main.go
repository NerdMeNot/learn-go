// A column the struct doesn't have makes Scan fail, even if you never asked for it by name.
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
	ID   int64  `bun:",pk,autoincrement"`
	Name string `bun:",notnull"`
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
	if _, err := db.NewCreateTable().Model((*User)(nil)).Exec(ctx); err != nil {
		return err
	}
	if _, err := db.NewInsert().Model(&User{Name: "Alice"}).Exec(ctx); err != nil {
		return err
	}

	// Somebody else's migration adds a column. This program was built before that.
	if _, err := db.ExecContext(ctx, "ALTER TABLE users ADD COLUMN nickname TEXT DEFAULT 'al'"); err != nil {
		return err
	}

	var users []User
	err = db.NewSelect().Model(&users).Scan(ctx)
	fmt.Println("Model(&users).Scan:", err)

	var raw []User
	err = db.NewRaw("SELECT * FROM users").Scan(ctx, &raw)
	fmt.Println("NewRaw(SELECT *): ", err)

	// Bun can be told to skip columns it doesn't know.
	lenient := bun.NewDB(sqldb, sqlitedialect.New(), bun.WithDiscardUnknownColumns())
	var again []User
	err = lenient.NewRaw("SELECT * FROM users").Scan(ctx, &again)
	fmt.Println("WithDiscardUnknownColumns:", err, again)
	return nil
}
