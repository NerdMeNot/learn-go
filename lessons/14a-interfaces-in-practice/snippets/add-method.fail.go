package main

import "fmt"

// Version 2 of a Store interface adds Delete.
type Store interface {
	Get(key string) (string, bool)
	Put(key, value string)
	Delete(key string) // new in version 2
}

// Two implementations, written against version 1.
type memStore map[string]string

func (m memStore) Get(k string) (string, bool) { v, ok := m[k]; return v, ok }
func (m memStore) Put(k, v string)             { m[k] = v }

type nullStore struct{}

func (nullStore) Get(string) (string, bool) { return "", false }
func (nullStore) Put(string, string)        {}

func save(s Store) { s.Put("lang", "go") }

func main() {
	save(memStore{})
	save(nullStore{})
	fmt.Println("saved")
}
