package main

import "runtime/pprof"

func main() {
	pprof.StartCPUProfile("cpu.pprof") // it wants somewhere to write, not a file name
	defer pprof.StopCPUProfile()
}
