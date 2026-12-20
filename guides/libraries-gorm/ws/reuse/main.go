// A *gorm.DB you keep in a variable remembers every Where you add to it.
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
	users := []User{
		{Name: "Alice", Age: 31, Active: true},
		{Name: "Bob", Age: 45, Active: true},
		{Name: "Chen", Age: 28, Active: true},
	}
	if err := db.Create(&users).Error; err != nil {
		return err
	}

	count := func(label string, q *gorm.DB, minAge, maxAge int) {
		var over, under int64
		q.Where("age >= ?", minAge).Count(&over)
		q.Where("age < ?", maxAge).Count(&under)
		fmt.Printf("%-12s age >= %d: %d    age < %d: %d\n", label, minAge, over, maxAge, under)
	}

	// Three active users: 28, 31 and 45. So there should be two at 30 or over, and one under.
	active := db.Model(&User{}).Where("active = ?", true)
	count("reused:", active, 30, 30)

	// The docs' fix: end the chain with Session, and every Where starts from the same place.
	safe := db.Model(&User{}).Where("active = ?", true).Session(&gorm.Session{})
	count("with Session:", safe, 30, 30)
	return nil
}
