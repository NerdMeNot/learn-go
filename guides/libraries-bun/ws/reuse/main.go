// A select query kept in a variable keeps every Where added to it.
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
	Age    int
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
	users := []User{
		{Name: "Alice", Age: 28, Active: true},
		{Name: "Bob", Age: 31, Active: true},
		{Name: "Carol", Age: 45, Active: true},
	}
	if _, err := db.NewInsert().Model(&users).Exec(ctx); err != nil {
		return err
	}

	active := db.NewSelect().Model((*User)(nil)).Where("active")

	over, err := active.Where("age >= ?", 30).Count(ctx)
	if err != nil {
		return err
	}
	under, err := active.Where("age < ?", 30).Count(ctx)
	if err != nil {
		return err
	}
	fmt.Println("30 or over:", over, "  under 30:", under)

	fmt.Println(active.String())

	active = db.NewSelect().Model((*User)(nil)).Where("active")
	over, err = active.Clone().Where("age >= ?", 30).Count(ctx)
	if err != nil {
		return err
	}
	under, err = active.Clone().Where("age < ?", 30).Count(ctx)
	if err != nil {
		return err
	}
	fmt.Println("with Clone, 30 or over:", over, "  under 30:", under)
	return nil
}
