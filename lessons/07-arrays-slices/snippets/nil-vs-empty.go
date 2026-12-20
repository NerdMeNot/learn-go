package main

import (
	"encoding/json"
	"fmt"
)

type Report struct {
	Days []int `json:"days"`
}

func main() {
	var a []int  // nil
	b := []int{} // empty, but not nil
	fmt.Println("a:", a, "len:", len(a), "nil:", a == nil)
	fmt.Println("b:", b, "len:", len(b), "nil:", b == nil)

	ja, _ := json.Marshal(Report{Days: a})
	jb, _ := json.Marshal(Report{Days: b})
	fmt.Println("json with nil:  ", string(ja))
	fmt.Println("json with empty:", string(jb))
}
