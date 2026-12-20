// Makes a month of supplier price lists: 30 files of 8 MB, each starting with that day's special.
// A stand-in for the files a real supplier would send.
package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {
	if err := os.MkdirAll("prices", 0o755); err != nil {
		panic(err)
	}
	row := []byte("carrots,1kg,1.20\n")
	rows := bytes.Repeat(row, 8<<20/len(row))
	for day := 1; day <= 30; day++ {
		data := append([]byte(fmt.Sprintf("special: soup number %02d\n", day)), rows...)
		if err := os.WriteFile(fmt.Sprintf("prices/day-%02d.csv", day), data, 0o644); err != nil {
			panic(err)
		}
	}
	fmt.Println("wrote 30 price lists, about 8 MB each")
}
