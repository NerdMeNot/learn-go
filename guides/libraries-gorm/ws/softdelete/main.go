// gorm.Model includes DeletedAt, so Delete hides a row instead of removing it.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Account struct {
	gorm.Model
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
	if err := db.AutoMigrate(&Account{}); err != nil {
		return err
	}

	acct := Account{Email: "alice@example.com"}
	if err := db.Create(&acct).Error; err != nil {
		return err
	}
	if err := db.Delete(&acct).Error; err != nil {
		return err
	}

	var visible, inTable int64
	db.Model(&Account{}).Count(&visible)
	db.Raw("SELECT count(*) FROM accounts").Scan(&inTable)
	fmt.Println("GORM says", visible, "accounts; the table has", inTable)

	// Alice comes back and signs up again.
	again := Account{Email: "alice@example.com"}
	fmt.Println("sign up again:", db.Create(&again).Error)

	// Unscoped skips the soft-delete rule and really deletes.
	if err := db.Unscoped().Delete(&acct).Error; err != nil {
		return err
	}
	fmt.Println("after Unscoped().Delete:", db.Create(&again).Error)
	return nil
}
