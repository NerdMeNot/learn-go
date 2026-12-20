// Two things GORM does not shout about: a failed Create nobody checked, and a Find that found nothing.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type User struct {
	ID    uint
	Name  string
	Email string `gorm:"uniqueIndex"`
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

	// Silent turns off GORM's own log lines, so you see only what the code gets back.
	cfg := &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)}
	db, err := gorm.Open(sqlite.Open(filepath.Join(dir, "app.db")), cfg)
	if err != nil {
		return err
	}
	if err := db.AutoMigrate(&User{}); err != nil {
		return err
	}

	// 1. Sign up the same email twice, and don't look at what Create returns.
	first := User{Name: "Alice", Email: "alice@example.com"}
	db.Create(&first)
	second := User{Name: "Alice again", Email: "alice@example.com"}
	db.Create(&second)
	fmt.Println("second signup, ID:", second.ID)

	var count int64
	db.Model(&User{}).Count(&count)
	fmt.Println("rows in the table:", count)

	res := db.Create(&second)
	fmt.Println("asking this time:", res.Error)

	// 2. Look up someone who isn't there.
	var u User
	res = db.Where("email = ?", "nobody@example.com").Find(&u)
	fmt.Printf("Find:  error=%v rows=%d name=%q\n", res.Error, res.RowsAffected, u.Name)

	res = db.Where("email = ?", "nobody@example.com").First(&u)
	fmt.Printf("First: error=%v is ErrRecordNotFound=%v\n", res.Error, errors.Is(res.Error, gorm.ErrRecordNotFound))

	// The generic API hands the error back as a return value.
	_, err = gorm.G[User](db).Where("email = ?", "nobody@example.com").First(context.Background())
	fmt.Println("G[User].First:", err)
	return nil
}
