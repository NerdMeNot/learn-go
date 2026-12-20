package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime/pprof"
)

func isPrime(n int) bool {
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			return false
		}
	}
	return n >= 2
}

func main() {
	f, _ := os.Create("cpu.pprof")
	pprof.StartCPUProfile(f) // start recording
	primes := 0
	for n := range 6_000_000 {
		if isPrime(n) {
			primes++
		}
	}
	pprof.StopCPUProfile() // stop, and finish the file
	f.Close()
	fmt.Println("primes:", primes)

	// The same as typing this in a terminal:
	fmt.Println("$ go tool pprof -top -nodecount=3 cpu.pprof")
	out, _ := exec.Command("go", "tool", "pprof", "-top", "-nodecount=3", "cpu.pprof").CombinedOutput()
	fmt.Print(string(out))
}
