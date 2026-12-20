package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/dgraph-io/badger/v4"
)

func main() {
	dir, err := os.MkdirTemp("", "links")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	db, err := badger.Open(badger.DefaultOptions(dir).WithLogger(nil))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// One transaction: all three keys land together, or none do.
	err = db.Update(func(txn *badger.Txn) error {
		for k, v := range map[string]string{
			"link/go":     "https://go.dev",
			"link/gopher": "https://go.dev/blog/gopher",
			"user/ana":    "ana@example.com",
		} {
			if err := txn.Set([]byte(k), []byte(v)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	// Read one key.
	err = db.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte("link/go"))
		if err != nil {
			return err
		}
		return item.Value(func(v []byte) error {
			fmt.Printf("link/go -> %s\n", v)
			return nil
		})
	})
	if err != nil {
		log.Fatal(err)
	}

	// Walk every key that starts with "link/", in sorted order.
	err = db.View(func(txn *badger.Txn) error {
		it := txn.NewIterator(badger.DefaultIteratorOptions)
		defer it.Close()
		for it.Seek([]byte("link/")); it.ValidForPrefix([]byte("link/")); it.Next() {
			fmt.Printf("%s\n", it.Item().Key())
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	// A key that expires by itself.
	err = db.Update(func(txn *badger.Txn) error {
		return txn.SetEntry(badger.NewEntry([]byte("session/ana"), []byte("abc123")).WithTTL(time.Second))
	})
	if err != nil {
		log.Fatal(err)
	}
	time.Sleep(1500 * time.Millisecond)
	err = db.View(func(txn *badger.Txn) error {
		_, err := txn.Get([]byte("session/ana"))
		return err
	})
	fmt.Println("session/ana after 1.5s:", err, errors.Is(err, badger.ErrKeyNotFound))
}
