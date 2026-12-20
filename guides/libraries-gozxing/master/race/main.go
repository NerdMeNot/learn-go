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
	// One bitmap, shared by four goroutines that each read it.
	bmp, err := gozxing.NewBinaryBitmapFromImage(m)
	check(err)

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := qrcode.NewQRCodeReader().Decode(bmp, nil)
			check(err)
			fmt.Println("goroutine", i, "read", result.GetText())
		}()
	}
	wg.Wait()
}
