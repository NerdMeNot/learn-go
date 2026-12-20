package main

import (
	"fmt"
	"log"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/klippa-app/go-pdfium/webassembly"
)

// rssMB reads this process's resident memory from /proc, in megabytes.
func rssMB() int {
	debug.FreeOSMemory()
	data, err := os.ReadFile("/proc/self/status")
	if err != nil {
		log.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if rest, ok := strings.CutPrefix(line, "VmRSS:"); ok {
			kb, _ := strconv.Atoi(strings.Fields(rest)[0])
			return kb / 1024
		}
	}
	return 0
}

func main() {
	fmt.Println("before webassembly.Init:", rssMB(), "MB")
	start := time.Now()
	pool, err := webassembly.Init(webassembly.Config{MinIdle: 1, MaxIdle: 1, MaxTotal: 1})
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	fmt.Println("Init took", time.Since(start).Round(10*time.Millisecond))
	fmt.Println("after webassembly.Init: ", rssMB(), "MB")

	start = time.Now()
	pdfium, err := pool.GetInstance(30 * time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer pdfium.Close()
	fmt.Println("GetInstance took", time.Since(start).Round(time.Microsecond))
}
