package profiling

import "io"

// CPUProfile runs f with the CPU profiler on, writing the profile to w. If a CPU profile is
// already running, it returns that error and does not run f. The profile must be complete
// in w when CPUProfile returns.
func CPUProfile(w io.Writer, f func()) error {
	panic("TODO: pprof.StartCPUProfile(w), check its error, run f, then pprof.StopCPUProfile()")
}
