// The order through github.com/bytedance/sonic, with its default
// configuration and with ConfigStd, which behaves like encoding/json.
package main

import (
	"fmt"
	"reflect"
	"runtime"

	"github.com/bytedance/sonic"
)

func main() {
	fmt.Println("GOARCH:", runtime.GOARCH)
	b, err := sonic.Marshal(sample)
	if err != nil {
		panic(err)
	}
	fmt.Printf("sonic, %d bytes:\n%s\n", len(b), b)

	var back Order
	if err := sonic.Unmarshal(b, &back); err != nil {
		panic(err)
	}
	fmt.Println("round trip equal:", reflect.DeepEqual(back, sample))

	in := []byte(`{"id": 1, "id": 2, "Customer": "Bob", "custmer": "Eve"}`)
	var o Order
	err = sonic.Unmarshal(in, &o)
	fmt.Printf("\nid=%d customer=%q err=%v\n", o.ID, o.Customer, err)

	// The same map and string with both configurations.
	html := map[string]string{"html": "<b>Tom & Jerry</b>"}
	fmt.Println("\nConfigDefault:", string(must(sonic.Marshal(html))))
	fmt.Println("ConfigStd:    ", string(must(sonic.ConfigStd.Marshal(html))))

	keys := map[string]int{}
	for i := range 20 {
		keys[fmt.Sprintf("k%02d", i)] = i
	}
	fmt.Println("distinct outputs of one map in 50 marshals, ConfigDefault:", distinct(sonic.ConfigDefault, keys))
	fmt.Println("distinct outputs of one map in 50 marshals, ConfigStd:    ", distinct(sonic.ConfigStd, keys))

}

func distinct(api sonic.API, v any) int {
	seen := map[string]bool{}
	for range 50 {
		b, err := api.Marshal(v)
		if err != nil {
			panic(err)
		}
		seen[string(b)] = true
	}
	return len(seen)
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}
