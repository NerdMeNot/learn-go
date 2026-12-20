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

func newWatcher(path string) *fsnotify.Watcher {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	if err := w.Add(path); err != nil {
		log.Fatal(err)
	}
	return w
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

	for _, target := range []string{"app.log", "."} {
		os.WriteFile("app.log", []byte("started\n"), 0o644)
		w := newWatcher(target)

		f, err := os.Open("app.log") // something else has the file open
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("watching %q, then delete app.log while it is open\n", target)
		os.Remove("app.log")
		show(w)

		fmt.Println("close it")
		f.Close()
		show(w)
		w.Close()
	}
}
