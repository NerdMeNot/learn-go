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
	for _, k := range []string{"note:1", "note:2", "note:3"} {
		db.Set([]byte(k), []byte("x"), pebble.NoSync)
	}

	iter, err := db.NewIter(nil)
	if err != nil {
		log.Fatal(err)
	}
	defer iter.Close()

	var kept, copied [][]byte
	for iter.First(); iter.Valid(); iter.Next() {
		kept = append(kept, iter.Key())
		copied = append(copied, append([]byte(nil), iter.Key()...))
	}
	for i := range kept {
		fmt.Printf("kept %s   copied %s\n", kept[i], copied[i])
	}
}
