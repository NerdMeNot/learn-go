package main

import (
	"fmt"
	"strings"
)

// Logger is a small piece of behaviour on its own.
type Logger struct {
	prefix string
	lines  []string
}

func (l *Logger) Log(msg string) { l.lines = append(l.lines, l.prefix+msg) }

// Store is not a kind of Logger. It has one, embedded: Logger's methods are
// promoted, so a Store can be asked to Log directly.
type Store struct {
	*Logger
	items map[string]int
}

func (s *Store) Add(name string, n int) {
	s.items[name] += n
	s.Log(fmt.Sprintf("added %d %s", n, name))
}

func main() {
	s := &Store{Logger: &Logger{prefix: "[store] "}, items: map[string]int{}}
	s.Add("apples", 3)
	s.Add("pears", 2)
	fmt.Println(strings.Join(s.lines, "\n"))
	fmt.Println(s.items["apples"], s.items["pears"])
}
