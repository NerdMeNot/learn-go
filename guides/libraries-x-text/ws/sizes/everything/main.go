package main

import (
	"fmt"

	"golang.org/x/text/cases"
	"golang.org/x/text/collate"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

func main() {
	fmt.Println(cases.Upper(language.Turkish).String("hello"))
	collate.New(language.Swedish).SortStrings([]string{"b", "a"})
	message.NewPrinter(language.German).Printf("hello %d\n", 1234567)
	fmt.Println(japanese.ShiftJIS.NewEncoder().String("a"))
	fmt.Println(simplifiedchinese.GBK.NewEncoder().String("a"))
}
