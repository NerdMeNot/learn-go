package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime/pprof"
	"strconv"
	"strings"
)

// checksum is where the time goes. Two functions call it.
func checksum(b []byte) uint32 {
	h := uint32(2166136261)
	for _, c := range b {
		h ^= uint32(c)
		h *= 16777619
	}
	return h
}

// handle does little itself: it hands the request to others.
func handle(req []byte) uint32 {
	fields := strings.Fields(string(req[:64]))
	return checksum(req) + uint32(len(strconv.Itoa(len(fields))))
}

// audit checks every request again.
func audit(reqs [][]byte) (sum uint32) {
	for _, r := range reqs {
		sum += checksum(r)
	}
	return sum
}

func pprofCmd(args ...string) {
	fmt.Println("$ go tool pprof", strings.Join(args, " "))
	out, err := exec.Command("go", append([]string{"tool", "pprof"}, args...)...).CombinedOutput()
	if err != nil {
		panic(err)
	}
	fmt.Print(string(out))
}

func main() {
	reqs := make([][]byte, 200)
	for i := range reqs {
		reqs[i] = []byte(strings.Repeat(fmt.Sprintf("GET /item/%d ", i), 4000))
	}
	f, _ := os.Create("cpu.pprof")
	pprof.StartCPUProfile(f)
	var sum uint32
	for range 25 {
		for _, r := range reqs {
			sum += handle(r)
		}
		sum += audit(reqs)
	}
	pprof.StopCPUProfile()
	f.Close()
	fmt.Println("sum:", sum)

	pprofCmd("-top", "-nodecount=6", "cpu.pprof")
	pprofCmd("-top", "-cum", "-nodecount=6", "cpu.pprof")
}
