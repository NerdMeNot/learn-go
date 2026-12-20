package main

import "fmt"

// loads counts how often the slow source was asked: every miss costs one load.
var loads int

// loadUser stands in for a database query or an HTTP call.
func loadUser(id int) string {
	loads++
	return fmt.Sprintf("user-%d", id)
}

// requests is the same sequence of lookups every program on the page makes.
var requests = []int{1, 2, 1, 3, 1, 4, 2, 1}
