// Refunds from the terminal, for the support team.
//
//	shop refund <order> <amount>
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"shop/refunds"
	"shop/store"
	"strconv"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 4 || os.Args[1] != "refund" {
		log.Fatal("usage: shop refund <order> <amount>")
	}
	id, err1 := strconv.Atoi(os.Args[2])
	amount, err2 := strconv.Atoi(os.Args[3])
	if err1 != nil || err2 != nil {
		log.Fatal("that's not a refund")
	}

	orders, err := store.Open("shop.db")
	if err != nil {
		log.Fatal(err)
	}
	defer orders.Close()

	err = refunds.New(orders).Refund(context.Background(), id, amount)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("refunded $%d\n", amount)
}
