package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	"example.com/pdfdemo/testpdf"
)

func main() {
	ctx := context.Background()

	// How do the two built-in configurations differ?
	loaded := reflect.ValueOf(model.NewDefaultConfiguration()).Elem()
	stateless := reflect.ValueOf(model.NewStatelessConfiguration()).Elem()
	for i := 0; i < loaded.NumField(); i++ {
		name := loaded.Type().Field(i).Name
		a, b := loaded.Field(i), stateless.Field(i)
		if !a.CanInterface() || name == "CreationDate" || name == "Path" {
			continue
		}
		if !reflect.DeepEqual(a.Interface(), b.Interface()) {
			fmt.Printf("%s: loaded=%v stateless=%v\n", name, a.Interface(), b.Interface())
		}
	}
	fmt.Printf("PermissionsNone=%#x PermissionsPrint=%#x\n", int(model.PermissionsNone), int(model.PermissionsPrint))

	// And what does that do to an encrypted file?
	dir, err := os.MkdirTemp("", "pdfs")
	check(err)
	defer os.RemoveAll(dir)
	book := filepath.Join(dir, "book.pdf")
	check(testpdf.Make(book, "Book", 2))

	withPW := model.NewStatelessConfiguration()
	withPW.UserPW, withPW.OwnerPW = "open", "boss"
	configs := []struct {
		name string
		conf *model.Configuration
	}{
		{"loaded", model.NewAESConfiguration("open", "boss", 256)},
		{"stateless", withPW},
	}
	for _, c := range configs {
		out := filepath.Join(dir, c.name+".pdf")
		check(api.EncryptFile(ctx, book, out, c.conf))

		f, err := os.Open(out)
		check(err)
		p, err := api.Permissions(ctx, f, c.conf)
		check(err)
		f.Close()
		fmt.Printf("encrypted with the %s configuration: printing allowed=%t\n", c.name, p&int(model.PermissionPrintRev3) != 0)
	}
}

func check(err error) {
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
