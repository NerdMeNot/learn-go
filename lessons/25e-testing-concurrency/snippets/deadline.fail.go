package jobs

// Wait returns the next result. If no result ever comes, it waits for ever.
func Wait(results <-chan int) int { return <-results }
