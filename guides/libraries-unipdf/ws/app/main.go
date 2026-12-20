package main

import (
	"fmt"
	"os"

	"github.com/unidoc/unipdf/v5/common/license"
	"github.com/unidoc/unipdf/v5/creator"
)

func main() {
	// With an account you would put your key in this variable. We have none.
	if key := os.Getenv("UNIPDF_API_KEY"); key != "" {
		if err := license.SetMeteredKey(key); err != nil {
			fmt.Println("key:", err)
			os.Exit(1)
		}
	}

	c := creator.New()
	c.NewPage()

	inv := c.NewInvoice()
	inv.SetNumber("1042")
	inv.SetDate("18 Dec 2026")
	inv.SetSellerAddress(&creator.InvoiceAddress{Name: "Lamp Co", City: "London"})
	inv.SetBuyerAddress(&creator.InvoiceAddress{Name: "A. Reader", City: "Tokyo"})
	inv.AddLine("Desk lamp", "1", "20.00", "20.00")
	inv.AddLine("Bulbs", "3", "8.58", "25.75")
	inv.SetTotal("45.75")
	if err := c.Draw(inv); err != nil {
		fmt.Println("draw:", err)
		os.Exit(1)
	}

	if err := c.WriteToFile("invoice.pdf"); err != nil {
		fmt.Println("write:", err)
		os.Exit(1)
	}
	fmt.Println("wrote invoice.pdf")
}
