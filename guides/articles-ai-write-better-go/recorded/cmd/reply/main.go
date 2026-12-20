// reply prints what was said in one recorded session, exactly as it was recorded.
//
//	go run ./cmd/reply todo-with-2
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func main() {
	data, err := os.ReadFile("recordings/" + os.Args[1] + ".json")
	if err != nil {
		log.Fatal(err)
	}
	var rec struct {
		Model    string
		Recorded string
		Turns    []struct{ Role, Text string }
	}
	if err := json.Unmarshal(data, &rec); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("[%s, recorded %s]\n", rec.Model, rec.Recorded[:10])
	for _, t := range rec.Turns {
		fmt.Printf("\n----- %s -----\n\n%s\n", t.Role, t.Text)
	}
}
