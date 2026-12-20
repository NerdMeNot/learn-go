package mocks

import (
	"context"
	"signup/model"
)

type UserRepository struct {
	CreateFunc func(ctx context.Context, u model.User) (int64, error)
	GetFunc    func(ctx context.Context, id int64) (model.User, error)
	DeleteFunc func(ctx context.Context, id int64) error
}

func (m *UserRepository) Delete(ctx context.Context, id int64) error {
	return m.DeleteFunc(ctx, id)
}

func (m *UserRepository) Create(ctx context.Context, u model.User) (int64, error) {
	return m.CreateFunc(ctx, u)
}

func (m *UserRepository) Get(ctx context.Context, id int64) (model.User, error) {
	return m.GetFunc(ctx, id)
}
