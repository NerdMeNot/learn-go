package main

import (
	"fmt"
	"log"
	"os"
	"syscall"

	"github.com/dgraph-io/badger/v4"
)

func main() {
	dir, err := os.MkdirTemp("", "footprint")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	db, err := badger.Open(badger.DefaultOptions(dir).WithLogger(nil))
	if err != nil {
		log.Fatal(err)
	}
	db.Update(func(txn *badger.Txn) error {
		return txn.Set([]byte("hello"), []byte("world"))
	})

	list := func(label string) {
		fmt.Println(label)
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			info, _ := e.Info()
			st := info.Sys().(*syscall.Stat_t)
			fmt.Printf("  %-14s size %10d bytes, %10d on disk\n", e.Name(), info.Size(), st.Blocks*512)
		}
	}
	list("one key written, database open:")

	// Opening the same directory a second time.
	_, err = badger.Open(badger.DefaultOptions(dir).WithLogger(nil))
	fmt.Println("second Open:", err)

	db.Close()
	list("after Close:")
}
