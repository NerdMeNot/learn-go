package main

import (
	"fmt"

	"github.com/boombuler/barcode/code128"
	"github.com/boombuler/barcode/qr"
)

func main() {
	var ticketID string // a lookup that found nothing

	code, err := qr.Encode(ticketID, qr.M, qr.Auto)
	fmt.Printf("qr:      %v bounds %v, content %q\n", err, code.Bounds(), code.Content())

	_, err = code128.Encode(ticketID)
	fmt.Println("code128:", err)
}
