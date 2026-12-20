package counter

// Counter counts hits. It has no lock.
type Counter struct{ n int }

func (c *Counter) Hit()       { c.n++ }
func (c *Counter) Value() int { return c.n }
