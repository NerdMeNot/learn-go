package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

func main() {
	body := []byte(`{"n": 30, "big": 9007199254740993, "s": "hi", "ok": true, "list": [1, 2], "obj": {}, "none": null}`)

	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		fmt.Println(err)
		return
	}
	for _, k := range slices.Sorted(maps.Keys(data)) {
		fmt.Printf("%-5s %-24T %v\n", k, data[k], data[k])
	}
	fmt.Printf("big as an int: %d\n", int64(data["big"].(float64)))
}
