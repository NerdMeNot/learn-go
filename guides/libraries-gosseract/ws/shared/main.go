package main

import (
	"fmt"
	"sync"

	"github.com/otiai10/gosseract/v2"

	"example.com/gosseractdemo/internal/scan"
)

func main() {
	pics := map[string][]byte{
		"ALPHA": scan.PNG(scan.Lines(1, "ALPHA")),
		"BRAVO": scan.PNG(scan.Lines(1, "BRAVO")),
	}
	client := gosseract.NewClient()
	defer client.Close()

	wrong := 0
	var mu sync.Mutex
	var wg sync.WaitGroup
	for want, png := range pics {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				client.SetImageFromBytes(png)
				got, _ := client.Text()
				if got != want {
					mu.Lock()
					wrong++
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	fmt.Println("wrong answers out of 40:", wrong)
}
