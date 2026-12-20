// Six words, a pool of three workers: results come back in the order you submitted them,
// and a task that fails tells you why.
package main

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/alitto/pond/v2"
)

func main() {
	pool := pond.NewResultPool[string](3)

	var active, peak atomic.Int32
	words := []string{"ada", "grace", "edsger", "barbara", "ken", "margaret"}

	group := pool.NewGroup()
	for i, w := range words {
		group.SubmitErr(func() (string, error) {
			n := active.Add(1)
			defer active.Add(-1)
			for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
			}

			// The first words are the slowest, so they finish last.
			time.Sleep(time.Duration(len(words)-i) * 20 * time.Millisecond)
			return strings.ToUpper(w), nil
		})
	}

	results, err := group.Wait()
	fmt.Println("results:", results, "err:", err)
	fmt.Println("most running at once:", peak.Load())

	task := pool.SubmitErr(func() (string, error) {
		return "", errors.New("no such word")
	})
	_, err = task.Wait()
	fmt.Println("one failing task:", err)

	pool.StopAndWait()
	fmt.Println("submitted:", pool.SubmittedTasks(), "successful:", pool.SuccessfulTasks(), "failed:", pool.FailedTasks())
}
