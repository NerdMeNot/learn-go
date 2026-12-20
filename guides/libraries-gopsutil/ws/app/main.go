// A tiny "what machine is this?" report, the kind a tool prints when
// someone files a bug and you want to know where it ran.
package main

import (
	"fmt"
	"log"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

const gib = 1 << 30

func main() {
	h, err := host.Info()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("host    %s, up %s\n", h.Platform, time.Duration(h.Uptime)*time.Second)
	fmt.Printf("kernel  %s on %s\n", h.KernelVersion, h.KernelArch)

	cores, err := cpu.Counts(true)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("cpu     %d logical cores (Go sees %d)\n", cores, runtime.NumCPU())

	m, err := mem.VirtualMemory()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("memory  %.1f of %.1f GiB used\n", float64(m.Used)/gib, float64(m.Total)/gib)

	d, err := disk.Usage("/")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("disk /  %.1f of %.1f GiB used\n", float64(d.Used)/gib, float64(d.Total)/gib)
}
