package service

import (
	"context"
	"errors"
	"signup/mocks"
	"signup/model"
	"testing"
)

func TestFindReturnsPhone(t *testing.T) {
	repo := &mocks.UserRepository{
		GetFunc: func(ctx context.Context, id int64) (model.User, error) {
			return model.User{ID: 1, Email: "ada@example.com", Phone: "555-0142"}, nil
		},
	}
	u, err := New(repo).Find(t.Context(), 1)
	if err != nil || u.Phone != "555-0142" {
		t.Fatalf("got %+v, %v", u, err)
	}
}

func TestSignUpEmailTaken(t *testing.T) {
	repo := &mocks.UserRepository{
		CreateFunc: func(ctx context.Context, u model.User) (int64, error) {
			return 0, model.ErrEmailTaken
		},
	}
	_, err := New(repo).SignUp(t.Context(), model.User{Email: "ada@example.com"})
	if !errors.Is(err, model.ErrEmailTaken) {
		t.Fatalf("got %v, want ErrEmailTaken", err)
	}
}

func TestSignUpSavesPhone(t *testing.T) {
	var saved model.User
	repo := &mocks.UserRepository{
		CreateFunc: func(ctx context.Context, u model.User) (int64, error) {
			saved = u // keep whatever the service hands us
			return 1, nil
		},
	}
	_, err := New(repo).SignUp(t.Context(), model.User{Email: "ada@example.com", Phone: "555-0142"})
	if err != nil || saved.Phone != "555-0142" {
		t.Fatalf("saved %+v, %v", saved, err)
	}
}
