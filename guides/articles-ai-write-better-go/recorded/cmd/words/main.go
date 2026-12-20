// words counts the words in what the assistant said back to us, per task, with and
// without the skill. Each number is the average of three sessions.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	fmt.Printf("%-10s %13s %10s\n", "task", "without skill", "with skill")
	for _, task := range []string{"todo", "inventory", "users", "average", "names"} {
		fmt.Printf("%-10s %13.0f %10.0f\n", task, mean(task, "without"), mean(task, "with"))
	}
}

func mean(task, arm string) float64 {
	paths, _ := filepath.Glob(fmt.Sprintf("recordings/%s-%s-*.json", task, arm))
	total := 0
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			log.Fatal(err)
		}
		var rec struct {
			Turns []struct{ Text string }
		}
		if err := json.Unmarshal(data, &rec); err != nil {
			log.Fatal(err)
		}
		total += len(strings.Fields(rec.Turns[1].Text))
	}
	return math.RoundToEven(float64(total) / float64(len(paths)))
}
