package main

import "fmt"

// Todo is one item on the list.
type Todo struct {
	ID    int
	Title string
	Done  bool
}

// String shows a todo as a checklist line.
func (t Todo) String() string {
	mark := " "
	if t.Done {
		mark = "x"
	}
	return fmt.Sprintf("[%s] %d. %s", mark, t.ID, t.Title)
}

// MarkDone marks the todo as done.
func (t *Todo) MarkDone() {
	t.Done = true
}

// Describe returns the title with its id, for log lines.
func (t Todo) Describe() string {
	return fmt.Sprintf("#%d %s", t.ID, t.Title)
}
