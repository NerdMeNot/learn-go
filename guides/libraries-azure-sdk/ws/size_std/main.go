package main

import (
	"fmt"
	"net/http"
)

func main() {
	resp, err := http.Get("http://127.0.0.1:1/devstoreaccount1/reports/hello.txt")
	fmt.Println(resp, err)
}
