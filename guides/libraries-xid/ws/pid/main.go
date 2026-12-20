// Is the pid inside an ID the pid of this process?
package main

import (
	"fmt"
	"hash/crc32"
	"os"

	"github.com/rs/xid"
)

func main() {
	id := xid.New()
	fmt.Println("os.Getpid():  ", os.Getpid())
	fmt.Println("id.Pid():     ", id.Pid())

	// What v1.6.0's init does when /proc/self/cpuset is longer than one byte.
	b, _ := os.ReadFile("/proc/self/cpuset")
	fmt.Printf("cpuset has %d bytes\n", len(b))
	fmt.Println("pid XOR crc32:", uint16(os.Getpid()^int(crc32.ChecksumIEEE(b))))
}
