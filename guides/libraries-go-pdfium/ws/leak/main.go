package main

import (
	"fmt"
	"log"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"

	"example.com/pdfdemo/sample"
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
	cleanup := len(os.Args) > 1 && os.Args[1] == "cleanup"

	pool, err := webassembly.Init(webassembly.Config{MinIdle: 1, MaxIdle: 1, MaxTotal: 1})
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	pdfium, err := pool.GetInstance(30 * time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer pdfium.Close()

	data := sample.Invoice()
	doc, err := pdfium.OpenDocument(&requests.OpenDocument{File: &data})
	if err != nil {
		log.Fatal(err)
	}
	defer pdfium.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document})
	page := requests.Page{ByIndex: &requests.PageByIndex{Document: doc.Document, Index: 0}}

	fmt.Printf("cleanup=%v\n", cleanup)
	fmt.Printf("%3d renders: %4d MB\n", 0, rssMB())
	for i := 1; i <= 40; i++ {
		render, err := pdfium.RenderPageInDPI(&requests.RenderPageInDPI{Page: page, DPI: 150})
		if err != nil {
			log.Fatalf("render %d: %v", i, err)
		}
		if cleanup {
			render.Cleanup()
		}
		if i%10 == 0 {
			fmt.Printf("%3d renders: %4d MB\n", i, rssMB())
		}
	}
}
