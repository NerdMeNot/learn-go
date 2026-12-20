package main

import (
	"fmt"
	"sync"
)

var built int

// newSession stands for something costly: a connection, a parsed template.
func newSession(user string) *string {
	built++
	s := "session for " + user
	return &s
}

func main() {
	var sessions sync.Map
	for range 1000 {
		sessions.LoadOrStore("ana", newSession("ana")) // the argument is built on every call
	}
	fmt.Println("sessions built, LoadOrStore alone:", built)

	built = 0
	var cheaper sync.Map
	for range 1000 {
		if _, ok := cheaper.Load("ana"); !ok { // look first, build only when missing
			cheaper.LoadOrStore("ana", newSession("ana"))
		}
	}
	fmt.Println("sessions built, Load first:", built)
}
