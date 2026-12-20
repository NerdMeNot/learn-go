// Which JSON implementation is this program actually running?
package main

import (
	"fmt"
	"runtime"

	"github.com/bytedance/sonic"
)

func main() {
	fmt.Printf("built for %s with %s\n", runtime.GOARCH, runtime.Version())
	if sonic.APIKind == sonic.UseSonicJSON {
		fmt.Println("sonic.Marshal is: sonic")
	} else {
		fmt.Println("sonic.Marshal is: encoding/json")
	}

	stock := map[string]int{"leeds": 4, "cork": 12, "porto": 7}
	seen := map[string]bool{}
	for range 1000 {
		out, _ := sonic.Marshal(stock)
		seen[string(out)] = true
	}
	fmt.Printf("different outputs from marshalling one map 1,000 times: %d\n", len(seen))
}
