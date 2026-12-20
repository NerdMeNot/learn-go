package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"
	"github.com/tetratelabs/wazero"

	"example.com/pdfdemo/sample"
)

func main() {
	if err := os.MkdirAll("/tmp/invoices", 0o755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("/tmp/invoices/invoice.pdf", sample.Invoice(), 0o644); err != nil {
		log.Fatal(err)
	}

	fmt.Println("default settings:")
	try(webassembly.Config{}, "/tmp/invoices/invoice.pdf", "/etc/hostname", "/nowhere.pdf")

	fmt.Println("\nwith FSConfig mounting only /tmp/invoices, as /:")
	only := wazero.NewFSConfig().WithDirMount("/tmp/invoices", "/")
	try(webassembly.Config{FSConfig: only}, "/invoice.pdf", "/etc/hostname", "/nowhere.pdf")
}

func try(config webassembly.Config, paths ...string) {
	config.MinIdle, config.MaxIdle, config.MaxTotal = 1, 1, 1
	pool, err := webassembly.Init(config)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	pdfium, err := pool.GetInstance(30 * time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer pdfium.Close()

	for _, path := range paths {
		doc, err := pdfium.OpenDocument(&requests.OpenDocument{FilePath: &path})
		if err == nil {
			pdfium.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document})
		}
		fmt.Printf("  %-26s %v\n", path, err)
	}
}
