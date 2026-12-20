package profiling

import (
	"io"
	"runtime/pprof"
)

// CPUProfile runs f with the CPU profiler on, writing the profile to w. If a CPU profile is
// already running, it returns that error and does not run f. The profile must be complete
// in w when CPUProfile returns.
func CPUProfile(w io.Writer, f func()) error {
	if err := pprof.StartCPUProfile(w); err != nil {
		return err
	}
	defer pprof.StopCPUProfile() // StopCPUProfile returns once the profile is written
	f()
	return nil
}
