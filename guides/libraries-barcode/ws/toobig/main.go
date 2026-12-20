package main

import (
	"fmt"
	"strings"

	"github.com/boombuler/barcode/qr"
)

func main() {
	payload := strings.Repeat("x", 3000)

	_, err := qr.Encode(payload, qr.L, qr.Auto)
	msg := err.Error()
	fmt.Printf("Auto:    %d characters long, starts %q\n", len(msg), msg[:50])

	_, err = qr.Encode(payload, qr.L, qr.Unicode)
	fmt.Println("Unicode:", err)

	_, err = qr.Encode(payload[:2953], qr.L, qr.Unicode)
	fmt.Println("2953 bytes at level L:", err)
}
