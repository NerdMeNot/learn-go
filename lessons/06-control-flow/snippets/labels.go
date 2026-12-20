package main

import "fmt"

func main() {
rows:
	for row := range 3 {
		for col := range 3 {
			if col == 2 {
				continue rows // on to the next row
			}
			fmt.Println("row", row, "col", col)
		}
	}
}
