// A user table with GORM: describe a struct, get a table, then create, find and update rows.
package main

import (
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
	Email  string `gorm:"uniqueIndex"`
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

	// Create fills in the ID.
	alice := User{Name: "Alice", Email: "alice@example.com", Age: 31, Active: true}
	if err := db.Create(&alice).Error; err != nil {
		return err
	}
	fmt.Println("alice got ID", alice.ID)

	// Create also takes a slice, and inserts them in one statement.
	others := []User{
		{Name: "Bob", Email: "bob@example.com", Age: 45, Active: true},
		{Name: "Chen", Email: "chen@example.com", Age: 28},
	}
	result := db.Create(&others)
	if result.Error != nil {
		return result.Error
	}
	fmt.Println("inserted", result.RowsAffected, "more, IDs", others[0].ID, others[1].ID)

	// Find one row by a field, and a list by a condition.
	var found User
	if err := db.Where("email = ?", "bob@example.com").First(&found).Error; err != nil {
		return err
	}
	fmt.Println("found:", found.Name, found.Age)

	var over30 []User
	if err := db.Where("age > ?", 30).Order("age").Find(&over30).Error; err != nil {
		return err
	}
	for _, u := range over30 {
		fmt.Println("over 30:", u.Name)
	}

	// Update with a map, so zero values like 0 and false count too.
	if err := db.Model(&found).Updates(map[string]any{"age": 46}).Error; err != nil {
		return err
	}
	fmt.Println("bob is now", found.Age)

	// ToSQL shows the statement GORM would run, without running it.
	fmt.Println(db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return tx.Where("age > ?", 30).Order("age").Find(&over30)
	}))
	return nil
}
