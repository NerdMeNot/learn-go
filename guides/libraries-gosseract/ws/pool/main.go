package main

import (
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/otiai10/gosseract/v2"

	"example.com/gosseractdemo/internal/scan"
)

type job struct {
	want string
	png  []byte
}

func main() {
	alpha := scan.PNG(scan.Lines(1, "ALPHA"))
	bravo := scan.PNG(scan.Lines(1, "BRAVO"))

	jobs := make(chan job)
	var wrong atomic.Int32
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			client := gosseract.NewClient() // one per goroutine, never shared
			defer client.Close()
			for j := range jobs {
				client.SetImageFromBytes(j.png)
				got, _ := client.Text()
				if got != j.want {
					wrong.Add(1)
				}
			}
		}()
	}
	for i := range 40 {
		if i%2 == 0 {
			jobs <- job{"ALPHA", alpha}
		} else {
			jobs <- job{"BRAVO", bravo}
		}
	}
	close(jobs)
	wg.Wait()
	fmt.Println("wrong answers out of 40:", wrong.Load())
}
