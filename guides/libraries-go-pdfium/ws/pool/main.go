package main

import (
	"fmt"
	"log"
	"time"

	"github.com/klippa-app/go-pdfium/webassembly"
)

func main() {
	pool, err := webassembly.Init(webassembly.Config{MinIdle: 1, MaxIdle: 1, MaxTotal: 1})
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	first, err := pool.GetInstance(2 * time.Second)
	fmt.Println("first: ", err)
	start := time.Now()
	_, err = pool.GetInstance(2 * time.Second)
	fmt.Printf("second: %v after %s\n", err, time.Since(start).Round(time.Second))

	first.Close()
	again, err := pool.GetInstance(2 * time.Second)
	fmt.Println("after Close:", err)
	again.Close()
}
