package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"shop/app"
	"shop/gen/shopv1"
	"shop/refunds"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type server struct {
	shopv1.UnimplementedRefundsServer
	svc *refunds.Service
}

func (s server) Refund(ctx context.Context, req *shopv1.RefundRequest) (*shopv1.RefundResponse, error) {
	err := s.svc.Refund(ctx, int(req.Order), int(req.Amount))

	var tooMuch refunds.TooMuch
	switch {
	case err == nil:
		return &shopv1.RefundResponse{}, nil
	case errors.As(err, &tooMuch):
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, refunds.ErrNoOrder):
		return nil, status.Error(codes.NotFound, err.Error())
	case errors.Is(err, refunds.ErrNotPositive):
		return nil, status.Error(codes.InvalidArgument, err.Error())
	default:
		log.Print(err)
		return nil, status.Error(codes.Internal, "something broke on our side")
	}
}

func main() {
	svc, _, err := app.Open()
	if err != nil {
		log.Fatal(err)
	}
	lis, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatal(err)
	}

	s := grpc.NewServer()
	shopv1.RegisterRefundsServer(s, server{svc: svc})
	fmt.Println("listening on :9000")
	log.Fatal(s.Serve(lis))
}
