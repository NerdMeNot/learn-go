package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
	"weak"
)

type Image struct {
	Name   string
	Pixels []byte
}

// Cache hands out images and remembers them only while someone else holds them.
type Cache struct {
	mu    sync.Mutex
	items map[string]weak.Pointer[Image]
	loads int
}

func (c *Cache) Get(name string) *Image {
	c.mu.Lock()
	defer c.mu.Unlock()
	if img := c.items[name].Value(); img != nil {
		return img // still alive: a hit
	}
	c.loads++
	img := &Image{name, make([]byte, 1<<20)} // "load" it
	w := weak.Make(img)
	c.items[name] = w
	// When the image is collected, drop its entry, unless a newer one replaced it.
	runtime.AddCleanup(img, func(name string) {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.items[name] == w {
			delete(c.items, name)
		}
	}, name)
	return img
}

func (c *Cache) size() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

func main() {
	c := &Cache{items: map[string]weak.Pointer[Image]{}}
	a := c.Get("logo")
	b := c.Get("logo")
	fmt.Println("second Get is the same image:", a == b, "- loads:", c.loads)
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
	a, b = nil, nil

	for range 50 { // collect until the cleanup has run (explicit GCs keep this repeatable)
		if c.size() == 0 {
			break
		}
		runtime.GC()
		time.Sleep(5 * time.Millisecond)
	}
	fmt.Println("entries after the last user let go:", c.size())
	c.Get("logo")
	fmt.Println("Get again loads it again - loads:", c.loads)
}
