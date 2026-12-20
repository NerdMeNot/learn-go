// Fields that start with a lower-case letter.
package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
)

type Session struct {
	User  string
	token string
}

type Money struct {
	cents int
}

func main() {
	var wire bytes.Buffer
	if err := gob.NewEncoder(&wire).Encode(Session{"ada", "s3ss10n"}); err != nil {
		log.Fatal(err)
	}
	var back Session
	if err := gob.NewDecoder(&wire).Decode(&back); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%+v\n", back)

	err := gob.NewEncoder(&wire).Encode(Money{500})
	fmt.Println("Money:", err)
}
