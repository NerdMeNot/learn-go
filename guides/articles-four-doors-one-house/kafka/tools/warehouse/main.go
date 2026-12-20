// A stand-in for the warehouse's system: it asks for one refund over gRPC.
//
//	go run ./tools/warehouse <order> <amount>
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"shop/gen/shopv1"
	"strconv"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func main() {
	log.SetFlags(0)
	id, err1 := strconv.ParseInt(os.Args[1], 10, 64)
	amount, err2 := strconv.ParseInt(os.Args[2], 10, 64)
	if err1 != nil || err2 != nil {
		log.Fatal("usage: warehouse <order> <amount>")
	}

	conn, err := grpc.NewClient("localhost:9000",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	_, err = shopv1.NewRefundsClient(conn).Refund(context.Background(),
		&shopv1.RefundRequest{Order: id, Amount: amount})
	if err != nil {
		s := status.Convert(err)
		fmt.Printf("%s: %s\n", s.Code(), s.Message())
		return
	}
	fmt.Printf("OK: refunded $%d\n", amount)
}
