package search

import "time"

// First asks every backend and returns the first answer.
func First(backends ...func() string) string {
	answers := make(chan string) // unbuffered: the slower backends wait for ever
	for _, b := range backends {
		go func() { answers <- b() }()
	}
	return <-answers
}

func fast() string { return "fast" }

func slow() string {
	time.Sleep(10 * time.Millisecond)
	return "slow"
}
