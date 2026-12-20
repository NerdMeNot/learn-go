// Refunds from the terminal, for the support team.
//
//	shop refund <order> <amount>
package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"

	_ "modernc.org/sqlite"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 4 || os.Args[1] != "refund" {
		log.Fatal("usage: shop refund <order> <amount>")
	}
	id, err1 := strconv.Atoi(os.Args[2])
	amount, err2 := strconv.Atoi(os.Args[3])
	if err1 != nil || err2 != nil || amount <= 0 {
		log.Fatal("that's not a refund")
	}

	db, err := sql.Open("sqlite", "shop.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var paid int
	err = db.QueryRow(`SELECT paid FROM orders WHERE id = ?`, id).Scan(&paid)
	if errors.Is(err, sql.ErrNoRows) {
		log.Fatal("no such order")
	}
	if err != nil {
		log.Fatal(err)
	}

	// Nobody, ever, gets back more than they paid.
	if amount > paid {
		log.Fatalf("can't refund $%d: the customer only paid $%d", amount, paid)
	}

	_, err = db.Exec(`INSERT INTO refunds (order_id, amount) VALUES (?, ?)`, id, amount)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("refunded $%d\n", amount)
}
