package main

import (
	"fmt"
	"sync"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	m, err := qrcode.NewQRCodeWriter().Encode("https://go.dev/learn", gozxing.BarcodeFormat_QR_CODE, 0, 0, nil)
	check(err)

	var wg sync.WaitGroup
	var mu sync.Mutex
	texts := make([]string, 4)
	for i := range texts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// A bitmap and a reader for each goroutine, nothing shared.
			bmp, err := gozxing.NewBinaryBitmapFromImage(m)
			check(err)
			result, err := qrcode.NewQRCodeReader().Decode(bmp, nil)
			check(err)
			mu.Lock()
			texts[i] = result.GetText()
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println(texts)
}
