// The quick example: create a table from a struct, add rows, read them back, change one.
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
	Email  string `bun:",notnull,unique"`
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

	alice := &User{Name: "Alice", Email: "alice@example.com", Active: true}
	if _, err := db.NewInsert().Model(alice).Exec(ctx); err != nil {
		return err
	}
	fmt.Println("alice.ID after insert:", alice.ID)

	others := []User{
		{Name: "Bob", Email: "bob@example.com", Active: true},
		{Name: "Carol", Email: "carol@example.com", Active: false},
	}
	if _, err := db.NewInsert().Model(&others).Exec(ctx); err != nil {
		return err
	}
	fmt.Println("ids after bulk insert:", others[0].ID, others[1].ID)

	var active []User
	err = db.NewSelect().
		Model(&active).
		Where("active = ?", true).
		Order("name DESC").
		Scan(ctx)
	if err != nil {
		return err
	}
	for _, u := range active {
		fmt.Printf("active: %d %s\n", u.ID, u.Name)
	}

	res, err := db.NewUpdate().
		Model((*User)(nil)).
		Set("active = ?", false).
		Where("email = ?", "bob@example.com").
		Exec(ctx)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	fmt.Println("rows affected:", n)

	count, err := db.NewSelect().Model((*User)(nil)).Where("active").Count(ctx)
	if err != nil {
		return err
	}
	fmt.Println("active now:", count)

	q := db.NewSelect().Model((*User)(nil)).Where("name LIKE ?", "A%").Limit(5)
	fmt.Println(q.String())
	return nil
}
