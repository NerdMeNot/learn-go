package main

import (
	"encoding/json"
	"fmt"
	"log"

	"example.com/tasks/bite2/nullable"
	"example.com/tasks/bite2/plain"
)

func main() {
	for _, body := range []string{`{}`, `{"nickname":null}`, `{"nickname":"ada"}`} {
		var p plain.Profile
		if err := json.Unmarshal([]byte(body), &p); err != nil {
			log.Fatal(err)
		}
		var n nullable.Profile
		if err := json.Unmarshal([]byte(body), &n); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-20s plain: nil=%-5v   nullable: specified=%-5v null=%v\n",
			body, p.Nickname == nil, n.Nickname.IsSpecified(), n.Nickname.IsNull())
	}
}
