// Zero values are not sent.
package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
)

type Account struct {
	Name    string
	Balance int
	Frozen  bool
}

type Settings struct {
	Retries *int // nil means "use the default"
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	var wire bytes.Buffer
	enc := gob.NewEncoder(&wire)
	must(enc.Encode(Account{"ada", 100, true}))
	must(enc.Encode(Account{"bob", 0, false}))

	dec := gob.NewDecoder(&wire)
	var a Account // one variable, used twice
	for range 2 {
		must(dec.Decode(&a))
		fmt.Printf("%+v\n", a)
	}

	zero := 0
	var buf bytes.Buffer
	must(gob.NewEncoder(&buf).Encode(Settings{Retries: &zero}))
	var s Settings
	must(gob.NewDecoder(&buf).Decode(&s))
	fmt.Println("sent a pointer to 0, got:", s.Retries)
}
