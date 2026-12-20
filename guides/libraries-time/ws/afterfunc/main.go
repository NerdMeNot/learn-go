// Stopping a timer whose function is already running.
package main

import (
	"fmt"
	"time"
)

func main() {
	started := make(chan struct{})
	finished := make(chan struct{})

	timer := time.AfterFunc(10*time.Millisecond, func() {
		defer close(finished)
		close(started)
		time.Sleep(200 * time.Millisecond) // writing a report, say
		fmt.Println("job:  report written")
	})

	<-started
	fmt.Println("main: Stop returned", timer.Stop())
	fmt.Println("main: Stop is back already")

	<-finished
	fmt.Println("main: now the job has finished")
}
