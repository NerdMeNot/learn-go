package main

import (
	"fmt"
	"log"

	"github.com/cockroachdb/pebble/v2"
	"github.com/cockroachdb/pebble/v2/vfs"
)

func main() {
	db, err := pebble.Open("", &pebble.Options{FS: vfs.NewMem()})
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	for _, k := range []string{"user:1", "user:2", "zebra:1"} {
		db.Set([]byte(k), []byte("x"), pebble.NoSync)
	}

	// Looks like "all the user: keys". It is "everything from user: onwards".
	iter, _ := db.NewIter(nil)
	fmt.Println("no upper bound:")
	for iter.SeekGE([]byte("user:")); iter.Valid(); iter.Next() {
		fmt.Printf("  %s\n", iter.Key())
	}
	iter.Close()

	iter, _ = db.NewIter(&pebble.IterOptions{
		LowerBound: []byte("user:"),
		UpperBound: []byte("user;"),
	})
	fmt.Println("with upper bound:")
	for iter.First(); iter.Valid(); iter.Next() {
		fmt.Printf("  %s\n", iter.Key())
	}
	iter.Close()
}
