package goal

// HeapGoal returns the heap size at which the next GC cycle should finish,
// the way the runtime works it out from GOGC:
//
//	live + (live + roots) * gogc / 100
//
// where roots is the scannable stacks and globals. The goal is never below
// a minimum of 4 MiB * gogc / 100. A negative gogc means GOGC=off: no goal,
// so return the largest uint64.
func HeapGoal(live, roots uint64, gogc int) uint64 {
	panic("TODO: handle gogc < 0, apply the formula, then the minimum")
}
