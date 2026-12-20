// A bitmap holds uint32. An id that is bigger quietly becomes a different id.
package main

import (
	"fmt"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/RoaringBitmap/roaring/v2/roaring64"
)

func main() {
	var seen int64 = 705_032_705
	var newcomer int64 = 5_000_000_001 // 4,294,967,296 more than seen

	rb := roaring.New()
	rb.AddInt(int(seen))
	fmt.Println("roaring: seen", seen, "added")
	fmt.Println("roaring: has", newcomer, "been seen?", rb.ContainsInt(int(newcomer)))

	rb.AddInt(-1)
	fmt.Println("roaring: AddInt(-1) added", rb.Maximum())

	big := roaring64.New()
	big.Add(uint64(seen))
	fmt.Println("roaring64: has", newcomer, "been seen?", big.Contains(uint64(newcomer)))
}
