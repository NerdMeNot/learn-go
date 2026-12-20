package mocks

import (
	"context"
	"signup/model"
)

type UserService struct {
	SignUpFunc func(ctx context.Context, u model.User) (model.User, error)
	FindFunc   func(ctx context.Context, id int64) (model.User, error)
}

func (m *UserService) SignUp(ctx context.Context, u model.User) (model.User, error) {
	return m.SignUpFunc(ctx, u)
}

func (m *UserService) Find(ctx context.Context, id int64) (model.User, error) {
	return m.FindFunc(ctx, id)
}
