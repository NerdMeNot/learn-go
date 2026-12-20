package main

import "fmt"

func main() {
	todos := []Todo{
		{ID: 1, Title: "write the parser"},
		{ID: 2, Title: "add tests"},
		{ID: 3, Title: "update the README"},
	}

	for _, t := range todos {
		t.MarkDone()
	}

	for _, t := range todos {
		fmt.Println(t)
	}
}
