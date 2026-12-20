package limit

// MemoryLimit works out a Go memory limit from the contents of a cgroup v2
// memory.max file: a number of bytes, or "max" for no limit, followed by a
// newline. It returns the limit minus the headroom (0.1 keeps 10% back for
// memory the Go runtime doesn't manage), and false when there is no limit
// or the contents can't be read as one.
func MemoryLimit(memoryMax string, headroom float64) (int64, bool) {
	panic("TODO: trim the newline, handle \"max\", parse with strconv.ParseInt")
}
