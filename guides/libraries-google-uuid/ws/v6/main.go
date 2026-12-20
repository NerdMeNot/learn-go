// A version 6 UUID, with its timestamp read back two ways: by the library,
// and by the layout RFC 9562 gives (time_high, time_mid, time_low).
package main

import (
	"encoding/binary"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// 100-nanosecond ticks between 15 October 1582 and 1 January 1970.
const gregorianToUnix = 122192928000000000

func main() {
	id, err := uuid.NewV6()
	if err != nil {
		panic(err)
	}

	sec, nsec := id.Time().UnixTime()
	fromLibrary := time.Unix(sec, nsec).UTC()

	timeHigh := uint64(binary.BigEndian.Uint32(id[0:4]))
	timeMid := uint64(binary.BigEndian.Uint16(id[4:6]))
	timeLow := uint64(binary.BigEndian.Uint16(id[6:8]) & 0x0fff)
	ticks := int64(timeHigh<<28 | timeMid<<12 | timeLow)
	fromRFC := time.Unix(0, (ticks-gregorianToUnix)*100).UTC()

	fmt.Println(id, "version", id.Version())
	fmt.Println("clock now:       ", time.Now().UTC().Format("2006-01-02 15:04:05"))
	fmt.Println("Time() says:     ", fromLibrary.Format("2006-01-02 15:04:05"))
	fmt.Println("RFC layout says: ", fromRFC.Format("2006-01-02 15:04:05"))
}
