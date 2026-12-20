package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"

	"github.com/asticode/go-astiav"
)

func main() {
	free := len(os.Args) > 1 && os.Args[1] == "free"
	picture := make([]byte, 1280*720*3/2) // one 1280x720 YUV 4:2:0 picture
	report("start")
	for i := 0; i < 200; i++ {
		f := astiav.AllocFrame()
		f.SetWidth(1280)
		f.SetHeight(720)
		f.SetPixelFormat(astiav.PixelFormatYuv420P)
		if err := f.AllocBuffer(0); err != nil {
			log.Fatal(err)
		}
		if err := f.Data().SetBytes(picture, 1); err != nil {
			log.Fatal(err)
		}
		if free {
			f.Free()
		}
	}
	report("after 200 frames")
	runtime.GC()
	report("after runtime.GC()")
}

func report(label string) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("%-20s Go heap %4d KiB, process memory %4d MiB\n", label, m.HeapAlloc/1024, rss()/1024)
}

// rss is the process's resident memory in KiB, as Linux reports it.
func rss() int {
	b, err := os.ReadFile("/proc/self/status")
	if err != nil {
		log.Fatal(err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			var kb int
			fmt.Sscanf(strings.TrimPrefix(line, "VmRSS:"), "%d", &kb)
			return kb
		}
	}
	return 0
}
