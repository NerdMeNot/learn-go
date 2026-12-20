package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type Dims struct{ W, H int }

type Empty struct {
	N     int       `json:"n,omitempty"`
	OK    bool      `json:"ok,omitempty"`
	S     string    `json:"s,omitempty"`
	List  []int     `json:"list,omitempty"`
	Ptr   *int      `json:"ptr,omitempty"`
	When  time.Time `json:"when,omitempty"`
	Size  Dims      `json:"size,omitempty"`
	When2 time.Time `json:"when2,omitzero"`
	Size2 Dims      `json:"size2,omitzero"`
}

func main() {
	out, err := json.Marshal(Empty{})
	if err != nil {
		fmt.Println("cannot encode:", err)
		return
	}
	fmt.Println(string(out))
}
