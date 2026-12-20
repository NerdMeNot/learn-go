// Package users is the whole service: one function.
package users

import (
	"context"
	"fmt"

	"connectrpc.com/connect/v2"

	userv1 "example.com/users/gen"
)

var names = map[int32]string{42: "Ada"}

type Service struct{}

func (Service) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
	name, ok := names[req.GetId()]
	if !ok {
		msg := fmt.Sprintf("no user with id %d", req.GetId())
		return nil, connect.NewError(connect.CodeNotFound, msg)
	}
	return &userv1.GetUserResponse{Name: name}, nil
}
