// A many-to-many relation needs its join table registered before the first query.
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

type Order struct {
	ID       int64  `bun:",pk,autoincrement"`
	Customer string
	Items    []Item `bun:"m2m:order_to_items,join:Order=Item"`
}

type Item struct {
	ID     int64 `bun:",pk,autoincrement"`
	Name   string
	Orders []Order `bun:"m2m:order_to_items,join:Item=Order"`
}

type OrderToItem struct {
	OrderID int64  `bun:",pk"`
	Order   *Order `bun:"rel:belongs-to,join:order_id=id"`
	ItemID  int64  `bun:",pk"`
	Item    *Item  `bun:"rel:belongs-to,join:item_id=id"`
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// try runs f and reports a panic as text, so both attempts can print.
func try(f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return f()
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

	fmt.Println("without RegisterModel:")
	db := bun.NewDB(sqldb, sqlitedialect.New())
	err = try(func() error {
		var orders []Order
		return db.NewSelect().Model(&orders).Relation("Items").Scan(ctx)
	})
	fmt.Println(" ", err)

	fmt.Println("with RegisterModel:")
	db = bun.NewDB(sqldb, sqlitedialect.New())
	db.RegisterModel((*OrderToItem)(nil))
	for _, m := range []any{(*Order)(nil), (*Item)(nil), (*OrderToItem)(nil)} {
		if _, err := db.NewCreateTable().Model(m).Exec(ctx); err != nil {
			return err
		}
	}
	items := []Item{{Name: "tea"}, {Name: "cake"}}
	if _, err := db.NewInsert().Model(&items).Exec(ctx); err != nil {
		return err
	}
	order := &Order{Customer: "Alice"}
	if _, err := db.NewInsert().Model(order).Exec(ctx); err != nil {
		return err
	}
	links := []OrderToItem{
		{OrderID: order.ID, ItemID: items[0].ID},
		{OrderID: order.ID, ItemID: items[1].ID},
	}
	if _, err := db.NewInsert().Model(&links).Exec(ctx); err != nil {
		return err
	}
	var orders []Order
	if err := db.NewSelect().Model(&orders).Relation("Items").Scan(ctx); err != nil {
		return err
	}
	for _, o := range orders {
		fmt.Printf("  order %d for %s:", o.ID, o.Customer)
		for _, it := range o.Items {
			fmt.Print(" ", it.Name)
		}
		fmt.Println()
	}
	return nil
}
