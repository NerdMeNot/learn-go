// Deactivating a user with Updates(User{Active: false}) does nothing.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type User struct {
	ID     uint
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
	dir, err := os.MkdirTemp("", "gorm")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	db, err := gorm.Open(sqlite.Open(filepath.Join(dir, "app.db")), &gorm.Config{})
	if err != nil {
		return err
	}
	if err := db.AutoMigrate(&User{}); err != nil {
		return err
	}
	alice := User{Name: "Alice", Age: 31, Active: true}
	if err := db.Create(&alice).Error; err != nil {
		return err
	}

	// try prints what an update reported and what is in the table afterwards,
	// then puts the row back to active.
	try := func(label string, res *gorm.DB) {
		var u User
		db.First(&u, alice.ID)
		fmt.Printf("%-22s error=%v rows=%d  active afterwards=%v\n", label, res.Error, res.RowsAffected, u.Active)
		db.Model(&alice).Update("active", true)
	}

	// The obvious way: a struct with the one field you want to change.
	try("Updates(struct)", db.Model(&alice).Updates(User{Active: false}))

	// Three ways that work.
	try("Updates(map)", db.Model(&alice).Updates(map[string]any{"active": false}))
	try("Select + Updates", db.Model(&alice).Select("Active").Updates(User{Active: false}))
	try("Update(column, value)", db.Model(&alice).Update("active", false))

	// The generic API goes through the same code.
	rows, err := gorm.G[User](db).Where("id = ?", alice.ID).Updates(context.Background(), User{Active: false})
	fmt.Printf("%-22s error=%v rows=%d\n", "G[User].Updates", err, rows)
	return nil
}
