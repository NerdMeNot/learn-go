// A struct with an optional UUID field, sent as JSON.
package main

import (
	"encoding/json"
	"fmt"
	stduuid "uuid"

	"github.com/google/uuid"
)

type Google struct {
	Name     string    `json:"name"`
	ParentID uuid.UUID `json:"parent_id,omitempty"`
}

type Standard struct {
	Name     string       `json:"name"`
	ParentID stduuid.UUID `json:"parent_id,omitempty"`
}

type Pointer struct {
	Name     string     `json:"name"`
	ParentID *uuid.UUID `json:"parent_id,omitempty"`
}

type Null struct {
	Name     string        `json:"name"`
	ParentID uuid.NullUUID `json:"parent_id"`
}

func show(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	fmt.Printf("  %-8T %s\n", v, b)
}

func main() {
	fmt.Println("no parent set:")
	show(Google{Name: "root"})
	show(Standard{Name: "root"})
	show(Pointer{Name: "root"})
	show(Null{Name: "root"})

	fmt.Println("\nreading it back:")
	var p Google
	fmt.Println("  UUID, no field:      ", json.Unmarshal([]byte(`{"name":"root"}`), &p), p.ParentID == uuid.Nil)
	fmt.Println("  UUID, empty text:    ", json.Unmarshal([]byte(`{"name":"root","parent_id":""}`), &p))
	fmt.Println("  UUID, null:          ", json.Unmarshal([]byte(`{"name":"root","parent_id":null}`), &p))

	var n Null
	fmt.Println("  NullUUID, null:      ", json.Unmarshal([]byte(`{"name":"root","parent_id":null}`), &n), n.ParentID.Valid)
}
