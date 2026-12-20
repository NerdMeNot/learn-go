package main

import (
	"fmt"
	"log"
	"os"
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

	fmt.Println("write a new file")
	if err := os.WriteFile("notes.txt", []byte("hello\n"), 0o644); err != nil {
		log.Fatal(err)
	}
	show(w)

	fmt.Println("append a line")
	f, err := os.OpenFile("notes.txt", os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		log.Fatal(err)
	}
	f.WriteString("world\n")
	f.Close()
	show(w)

	fmt.Println("rename it")
	if err := os.Rename("notes.txt", "todo.txt"); err != nil {
		log.Fatal(err)
	}
	show(w)

	fmt.Println("delete it")
	if err := os.Remove("todo.txt"); err != nil {
		log.Fatal(err)
	}
	show(w)
}
