package config

// Config is the program's settings.
type Config struct {
	Port int
}

// Lazy returns a function that calls load the first time it is called and
// gives every caller, then and later, the same Config and error. load runs
// at most once, even when many goroutines call at the same moment, and not
// at all until someone asks: no init, no work at import time.
func Lazy(load func() (Config, error)) func() (Config, error) {
	panic("TODO: sync.OnceValues does exactly this")
}
