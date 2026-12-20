// Makes a thousand $40 orders. Then, for each one, asks for the $40 back
// twice at the same moment: once over HTTP, once over gRPC.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"shop/gen/shopv1"
	"strings"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	_ "modernc.org/sqlite"
)

const n = 1000

func main() {
	db, err := sql.Open("sqlite", "shop.db?_pragma=busy_timeout(5000)")
	check(err)
	defer db.Close()

	var first int
	check(db.QueryRow(`SELECT max(id) + 1 FROM orders`).Scan(&first))
	_, err = db.Exec(`
		WITH RECURSIVE ids(id) AS (SELECT ? UNION ALL SELECT id + 1 FROM ids LIMIT ?)
		INSERT INTO orders (id, paid) SELECT id, 40 FROM ids`, first, n)
	check(err)

	conn, err := grpc.NewClient("localhost:9000",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	check(err)
	defer conn.Close()
	warehouse := shopv1.NewRefundsClient(conn)

	for id := first; id < first+n; id++ {
		var wg sync.WaitGroup
		wg.Go(func() { // the customer, on the website
			res, err := http.PostForm(
				fmt.Sprintf("http://localhost:8080/orders/%d/refund", id),
				url.Values{"amount": {"40"}})
			check(err)
			res.Body.Close()
		})
		wg.Go(func() { // the warehouse, scanning the returned parcel
			warehouse.Refund(context.Background(),
				&shopv1.RefundRequest{Order: int64(id), Amount: 40})
		})
		wg.Wait()
	}

	// What actually left the building is whatever the payments provider was told.
	paid := map[int]int{}
	var total int
	payouts, err := os.ReadFile("payouts.log")
	check(err)
	for _, line := range strings.Split(string(payouts), "\n") {
		var id, amount int
		if _, err := fmt.Sscanf(line, "order %d: paid $%d", &id, &amount); err == nil && id >= first {
			paid[id]++
			total += amount
		}
	}
	var none, once, twice int
	for id := first; id < first+n; id++ {
		switch paid[id] {
		case 0:
			none++
		case 1:
			once++
		default:
			twice++
		}
	}

	fmt.Printf("%d orders, $40 each. every one asked for twice, at the same moment.\n\n", n)
	if none > 0 {
		fmt.Printf("never refunded:   %4d\n", none)
	}
	fmt.Printf("paid out once:    %4d\n", once)
	fmt.Printf("paid out twice:   %4d\n\n", twice)
	fmt.Printf("we owed  $%d\n", n*40)
	fmt.Printf("we paid  $%d\n", total)
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
