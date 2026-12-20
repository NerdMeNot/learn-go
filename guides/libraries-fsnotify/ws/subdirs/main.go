package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/fsnotify/fsnotify"
)

// show prints every event that arrives until things go quiet for 150ms.
// If add is true, it also watches every directory it hears about.
func show(w *fsnotify.Watcher, add bool) {
	for {
		select {
		case ev := <-w.Events:
			fmt.Println("   ", ev)
			if add && ev.Has(fsnotify.Create) {
				if info, err := os.Stat(ev.Name); err == nil && info.IsDir() {
					w.Add(ev.Name)
				}
			}
		case err := <-w.Errors:
			fmt.Println("    error:", err)
		case <-time.After(150 * time.Millisecond):
			return
		}
	}
}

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

	fmt.Println("make a folder, then put a file in it")
	os.Mkdir("a", 0o755)
	os.WriteFile("a/inside.txt", []byte("hi"), 0o644)
	show(w, false)

	fmt.Println("same thing, but add every new folder to the watcher")
	os.Mkdir("b", 0o755)
	show(w, true)
	os.WriteFile("b/inside.txt", []byte("hi"), 0o644)
	show(w, true)

	fmt.Println("now make the folder and the file in one go")
	os.Mkdir("c", 0o755)
	os.WriteFile("c/fast.txt", []byte("hi"), 0o644)
	show(w, true)
	fmt.Println("watching:", len(w.WatchList()), "paths")
}
