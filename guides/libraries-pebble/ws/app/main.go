package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/cockroachdb/pebble/v2"
)

func main() {
	dir, err := os.MkdirTemp("", "notes-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	// First run of the program: open the store and save three notes
	// (plus one user) in a single atomic batch.
	db, err := pebble.Open(dir, &pebble.Options{})
	if err != nil {
		log.Fatal(err)
	}
	batch := db.NewBatch()
	batch.Set([]byte("note:1"), []byte("buy milk"), nil)
	batch.Set([]byte("note:2"), []byte("call mum"), nil)
	batch.Set([]byte("note:10"), []byte("renew passport"), nil)
	batch.Set([]byte("user:1"), []byte("ada"), nil)
	if err := batch.Commit(pebble.Sync); err != nil {
		log.Fatal(err)
	}
	batch.Close()
	if err := db.Close(); err != nil {
		log.Fatal(err)
	}

	// Second run: open the same directory again. The notes are still there.
	db, err = pebble.Open(dir, &pebble.Options{})
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	value, closer, err := db.Get([]byte("note:2"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("note:2 = %s\n", value) // value is only valid until closer.Close()
	closer.Close()

	_, _, err = db.Get([]byte("note:99"))
	fmt.Println("note:99 missing:", errors.Is(err, pebble.ErrNotFound))

	// Every key that starts with "note:" and nothing else.
	// ";" is the byte right after ":", so it is the first key past the prefix.
	iter, err := db.NewIter(&pebble.IterOptions{
		LowerBound: []byte("note:"),
		UpperBound: []byte("note;"),
	})
	if err != nil {
		log.Fatal(err)
	}
	for iter.First(); iter.Valid(); iter.Next() {
		fmt.Printf("%s -> %s\n", iter.Key(), iter.Value())
	}
	if err := iter.Close(); err != nil {
		log.Fatal(err)
	}
}
