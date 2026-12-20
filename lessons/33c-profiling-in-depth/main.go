package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime/pprof"
	"strconv"
	"strings"
)

func isPrime(n int) bool {
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			return false
		}
	}
	return n >= 2
}

func countPrimes(limit int) int {
	count := 0
	for n := range limit {
		if isPrime(n) {
			count++
		}
	}
	return count
}

func main() {
	f, err := os.Create("cpu.pprof")
	if err != nil {
		panic(err)
	}
	pprof.StartCPUProfile(f) // sample the program 100 times a second from here...
	primes := countPrimes(6_000_000)
	pprof.StopCPUProfile() // ...to here
	f.Close()
	fmt.Println("primes below 6,000,000:", primes)

	// The same as `go tool pprof -top cpu.pprof` in a terminal: the first row is the
	// function the most samples landed in.
	out, err := exec.Command("go", "tool", "pprof", "-top", "cpu.pprof").Output()
	if err != nil {
		panic(err)
	}
	for line := range strings.Lines(string(out)) {
		fields := strings.Fields(line)
		if len(fields) >= 6 && strings.HasSuffix(fields[1], "%") {
			share, _ := strconv.ParseFloat(strings.TrimSuffix(fields[1], "%"), 64)
			fmt.Println("hottest function:", fields[5])
			fmt.Println("more than 80% of the samples:", share > 80)
			break
		}
	}
}
