package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

// show prints every event that arrives until things go quiet for 150ms.
func show(w *fsnotify.Watcher) {
	for {
		select {
		case ev := <-w.Events:
			fmt.Println("   ", ev)
		case err := <-w.Errors:
			fmt.Println("    error:", err)
		case <-time.After(150 * time.Millisecond):
			return
		}
	}
}

// showOnly is show, but it keeps only events about one file.
func showOnly(w *fsnotify.Watcher, name string) {
	for {
		select {
		case ev := <-w.Events:
			if filepath.Base(ev.Name) == name {
				fmt.Println("   ", ev)
			}
		case err := <-w.Errors:
			fmt.Println("    error:", err)
		case <-time.After(150 * time.Millisecond):
			return
		}
	}
}

// save writes a file the way many editors do: a temporary file, then a rename over the original.
func save(name, text string) {
	if err := os.WriteFile(name+".tmp", []byte(text), 0o644); err != nil {
		log.Fatal(err)
	}
	if err := os.Rename(name+".tmp", name); err != nil {
		log.Fatal(err)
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
	os.WriteFile("config.txt", []byte("v1\n"), 0o644)

	w, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer w.Close()
	if err := w.Add("config.txt"); err != nil {
		log.Fatal(err)
	}

	fmt.Println("edit in place")
	os.WriteFile("config.txt", []byte("v2\n"), 0o644)
	show(w)

	fmt.Println("save the editor way (temp file, then rename)")
	save("config.txt", "v3\n")
	show(w)
	fmt.Println("watching:", w.WatchList())

	fmt.Println("save again")
	save("config.txt", "v4\n")
	show(w)
	fmt.Println("(nothing arrived)")

	fmt.Println("instead: watch the folder, keep only config.txt")
	w2, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer w2.Close()
	if err := w2.Add("."); err != nil {
		log.Fatal(err)
	}
	save("config.txt", "v5\n")
	showOnly(w2, "config.txt")
	save("config.txt", "v6\n")
	showOnly(w2, "config.txt")
}
