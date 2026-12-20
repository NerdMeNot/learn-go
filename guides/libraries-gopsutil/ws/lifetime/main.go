// Process.CPUPercent next to Process.Percent, for a program that works
// for a second and then sits idle.
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

func spin(d time.Duration) {
	for end := time.Now().Add(d); time.Now().Before(end); {
	}
}

func main() {
	p, err := process.NewProcess(int32(os.Getpid()))
	if err != nil {
		log.Fatal(err)
	}
	report := func(label string) {
		t, _ := p.Times()
		created, _ := p.CreateTime()
		pct, _ := p.CPUPercent()
		fmt.Printf("%-15s used %.2fs of CPU in %.2fs, CPUPercent says %.1f%%\n",
			label, t.Total(), time.Since(time.UnixMilli(created)).Seconds(), pct)
	}

	spin(time.Second)
	report("after 1s work:")

	time.Sleep(3 * time.Second)
	report("after 3s idle:")

	now, _ := p.Percent(time.Second)
	fmt.Printf("Percent(1s), measured while idle: %.1f%%\n", now)
}
