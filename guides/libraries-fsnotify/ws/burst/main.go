package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/fsnotify/fsnotify"
)

func main() {
	dir, err := os.MkdirTemp("", "watch")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := os.Chdir(dir); err != nil {
		log.Fatal(err)
	}

	w, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer w.Close()
	if err := w.Add("."); err != nil {
		log.Fatal(err)
	}

	// One "save": a file written in five pieces, 20ms apart.
	go func() {
		f, err := os.Create("big.dat")
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		for i := 0; i < 5; i++ {
			f.Write(make([]byte, 1000))
			time.Sleep(20 * time.Millisecond)
		}
	}()

	// Reload once things have been quiet for 100ms.
	var reload <-chan time.Time
	writes := 0
	for {
		select {
		case ev := <-w.Events:
			fmt.Println(ev)
			if ev.Has(fsnotify.Write) {
				writes++
				reload = time.After(100 * time.Millisecond)
			}
		case err := <-w.Errors:
			log.Fatal(err)
		case <-reload:
			fmt.Printf("%d Write events, one reload\n", writes)
			return
		}
	}
}
