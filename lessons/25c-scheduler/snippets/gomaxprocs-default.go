package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

func main() {
	if os.Getenv("CHILD") == "1" { // the copy started below: report and stop
		fmt.Printf("NumCPU=%d GOMAXPROCS=%d\n", runtime.NumCPU(), runtime.GOMAXPROCS(0))
		return
	}
	quota, _ := os.ReadFile("/sys/fs/cgroup/cpu.max") // "max": no CPU limit on this container
	fmt.Printf("cgroup cpu.max: %s", quota)

	// Run this same program again, four ways.
	for _, c := range []struct {
		how  string
		argv []string
		env  string
	}{
		{"as it is", []string{os.Args[0]}, ""},
		{"taskset -c 0,1", []string{"taskset", "-c", "0,1", os.Args[0]}, ""},
		{"taskset -c 0", []string{"taskset", "-c", "0", os.Args[0]}, ""},
		{"GOMAXPROCS=8", []string{os.Args[0]}, "GOMAXPROCS=8"},
	} {
		cmd := exec.Command(c.argv[0], c.argv[1:]...)
		cmd.Env = append(os.Environ(), "CHILD=1", c.env)
		out, err := cmd.Output()
		if err != nil {
			panic(err)
		}
		fmt.Printf("%-16s %s", c.how+":", out)
	}
}
