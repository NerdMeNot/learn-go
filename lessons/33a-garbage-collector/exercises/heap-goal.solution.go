package goal

import "math"

// HeapGoal returns the heap size at which the next GC cycle should finish,
// the way the runtime works it out from GOGC:
//
//	live + (live + roots) * gogc / 100
//
// where roots is the scannable stacks and globals. The goal is never below
// a minimum of 4 MiB * gogc / 100. A negative gogc means GOGC=off: no goal,
// so return the largest uint64.
func HeapGoal(live, roots uint64, gogc int) uint64 {
	if gogc < 0 {
		return math.MaxUint64
	}
	g := uint64(gogc)
	goal := live + (live+roots)*g/100
	minimum := uint64(4<<20) * g / 100
	return max(goal, minimum)
}
