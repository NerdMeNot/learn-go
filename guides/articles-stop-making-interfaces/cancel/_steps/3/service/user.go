package service

import (
	"context"
	"signup/model"
	"signup/repository"
)

type UserService interface {
	SignUp(ctx context.Context, u model.User) (model.User, error)
	Find(ctx context.Context, id int64) (model.User, error)
	Delete(ctx context.Context, id int64) error
}

type userService struct {
	repo repository.UserRepository
}

func New(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) SignUp(ctx context.Context, u model.User) (model.User, error) {
	if u.Email == "" {
		return model.User{}, model.ErrNoEmail
	}
	id, err := s.repo.Create(ctx, u)
	if err != nil {
		return model.User{}, err
	}
	u.ID = id
	return u, nil
}

func (s *userService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *userService) Find(ctx context.Context, id int64) (model.User, error) {
	return s.repo.Get(ctx, id)
}
