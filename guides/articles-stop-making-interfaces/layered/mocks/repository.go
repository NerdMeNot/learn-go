package mocks

import (
	"context"
	"signup/model"
)

type UserRepository struct {
	CreateFunc func(ctx context.Context, u model.User) (int64, error)
	GetFunc    func(ctx context.Context, id int64) (model.User, error)
}

func (m *UserRepository) Create(ctx context.Context, u model.User) (int64, error) {
	return m.CreateFunc(ctx, u)
}

func (m *UserRepository) Get(ctx context.Context, id int64) (model.User, error) {
	return m.GetFunc(ctx, id)
}
