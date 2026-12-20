package main

import (
	"errors"
	"fmt"
	"sync"
)

type result struct {
	name string
	err  error
}

func thumbnail(photo string) result {
	if photo == "notes.txt" {
		return result{err: errors.New("notes.txt is not a photo")}
	}
	return result{name: "small-" + photo}
}

func main() {
	photos := []string{"dog.jpg", "notes.txt", "cake.jpg"}
	out := make([]result, len(photos))
	var wg sync.WaitGroup
	for i, photo := range photos {
		wg.Go(func() { out[i] = thumbnail(photo) })
	}
	wg.Wait()

	for _, r := range out {
		if r.err != nil {
			fmt.Println("skipped:", r.err)
			continue
		}
		fmt.Println("made:", r.name)
	}
}
