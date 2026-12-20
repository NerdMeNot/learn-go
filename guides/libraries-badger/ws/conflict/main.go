package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/dgraph-io/badger/v4"
)

func read(txn *badger.Txn, key []byte) (uint64, error) {
	item, err := txn.Get(key)
	if errors.Is(err, badger.ErrKeyNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	var n uint64
	err = item.Value(func(v []byte) error {
		n = binary.BigEndian.Uint64(v)
		return nil
	})
	return n, err
}

func write(txn *badger.Txn, key []byte, n uint64) error {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, n)
	return txn.Set(key, b)
}

func main() {
	dir, err := os.MkdirTemp("", "counter")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	db, err := badger.Open(badger.DefaultOptions(dir).WithLogger(nil))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	key := []byte("visits")

	// Two requests both read the counter, both add one, both try to save.
	a := db.NewTransaction(true)
	b := db.NewTransaction(true)
	na, _ := read(a, key)
	nb, _ := read(b, key)
	fmt.Println("a read", na, "and b read", nb)
	write(a, key, na+1)
	write(b, key, nb+1)
	fmt.Println("a commit:", a.Commit())
	fmt.Println("b commit:", b.Commit())

	// b lost, so its work is gone. The fix is to run the whole
	// read-modify-write again in a fresh transaction.
	err = db.Update(func(txn *badger.Txn) error {
		n, err := read(txn, key)
		if err != nil {
			return err
		}
		return write(txn, key, n+1)
	})
	var final uint64
	db.View(func(txn *badger.Txn) error {
		final, _ = read(txn, key)
		return nil
	})
	fmt.Println("after b runs again:", final, err)
}
