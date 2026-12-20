// Update and Delete refuse to run without a Where. A misspelt column is only found by the database.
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
	ID     int64 `bun:",pk,autoincrement"`
	Name   string
	Active bool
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
	users := []User{{Name: "Alice"}, {Name: "Bob"}}
	if _, err := db.NewInsert().Model(&users).Exec(ctx); err != nil {
		return err
	}

	_, err = db.NewDelete().Model((*User)(nil)).Exec(ctx)
	fmt.Println("Delete, no Where:      ", err)

	_, err = db.NewUpdate().Model((*User)(nil)).Set("active = ?", true).Exec(ctx)
	fmt.Println("Update, no Where:      ", err)

	n, err := db.NewSelect().Model((*User)(nil)).Count(ctx)
	fmt.Println("rows still there:", n, err)

	var typo []User
	err = db.NewSelect().Model(&typo).Where("actve = ?", true).Scan(ctx)
	fmt.Println("Where(\"actve = ?\"):    ", err)

	res, err := db.NewDelete().Model((*User)(nil)).Where("1 = 1").Exec(ctx)
	if err != nil {
		return err
	}
	gone, _ := res.RowsAffected()
	fmt.Println("Delete, Where(\"1 = 1\"): rows deleted:", gone)
	return nil
}
