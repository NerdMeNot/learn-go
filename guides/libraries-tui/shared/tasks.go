package main

// Task is one line of the task list every program on the page prints.
type Task struct {
	ID       int
	Title    string
	Priority int
	Status   string // "done", "todo" or "late"
}

var tasks = []Task{
	{1, "write the report", 2, "done"},
	{2, "review the budget", 1, "late"},
	{12, "book the venue", 3, "todo"},
	{31, "send the invitations", 2, "todo"},
}
