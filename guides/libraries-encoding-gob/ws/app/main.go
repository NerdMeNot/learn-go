// Two players go into a buffer as gob and come out into a different struct.
package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"log"
)

// Player is what the writer has.
type Player struct {
	Name  string
	Score int
	Tags  []string
}

// Card is what the reader wants: no Tags, a wider Score, a new Level.
type Card struct {
	Name  string
	Score int64
	Level int
}

func main() {
	var wire bytes.Buffer // could be a file or a network connection
	enc := gob.NewEncoder(&wire)
	for _, p := range []Player{{"ada", 90, []string{"vip"}}, {"bob", 72, nil}} {
		before := wire.Len()
		if err := enc.Encode(p); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("wrote %s: %d bytes\n", p.Name, wire.Len()-before)
	}

	dec := gob.NewDecoder(&wire)
	for {
		var c Card
		err := dec.Decode(&c)
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("read %+v\n", c)
	}
}
