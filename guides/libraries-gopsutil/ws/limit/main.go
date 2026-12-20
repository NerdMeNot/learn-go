// What gopsutil says about memory inside a container with a 256 MiB limit.
package main

import (
	"fmt"
	"log"

	"github.com/shirou/gopsutil/v4/docker"
	"github.com/shirou/gopsutil/v4/mem"
)

const mib = 1 << 20

func main() {
	m, err := mem.VirtualMemory()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("mem.VirtualMemory().Total          %5d MiB\n", m.Total/mib)

	c, err := docker.CgroupMemOwn()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("docker.CgroupMemOwn().MemLimit     %5d MiB\n", c.MemLimitInBytes/mib)
}
