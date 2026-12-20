package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"

	"example.com/chromemdemo/toy"
	"github.com/philippgille/chromem-go"
)

// fileName is how chromem-go names a document's file: the first four bytes of the
// SHA-256 of its ID, as eight hex characters (persistence.go, hash2hex).
func fileName(id string) [4]byte {
	sum := sha256.Sum256([]byte(id))
	return [4]byte(sum[:4])
}

func main() {
	// Look for two different IDs that get the same file name.
	seen := map[[4]byte]string{}
	var a, b string
	for i := 0; ; i++ {
		id := fmt.Sprintf("ticket-%d", i)
		if other, ok := seen[fileName(id)]; ok {
			a, b = other, id
			break
		}
		seen[fileName(id)] = id
	}
	fmt.Printf("%s and %s share the file name %x\n", a, b, fileName(a))

	dir, err := os.MkdirTemp("", "chromem")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	ctx := context.Background()

	db, err := chromem.NewPersistentDB(dir, false)
	if err != nil {
		panic(err)
	}
	c, err := db.CreateCollection("tickets", nil, toy.Embed)
	if err != nil {
		panic(err)
	}
	for _, id := range []string{a, b} {
		if err := c.AddDocument(ctx, chromem.Document{ID: id, Content: "Refunds arrive soon."}); err != nil {
			panic(err)
		}
	}
	fmt.Println("documents in memory:", c.Count())

	again, err := chromem.NewPersistentDB(dir, false)
	if err != nil {
		panic(err)
	}
	fmt.Println("documents after reopening the folder:", again.GetCollection("tickets", toy.Embed).Count())
}
