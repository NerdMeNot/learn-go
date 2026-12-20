package main

import "fmt"

func main() {
	names := []string{"ana", "bo", "cy"}
	for i := 0; i <= len(names); i++ {
		fmt.Println(i, names[i])
	}
}
