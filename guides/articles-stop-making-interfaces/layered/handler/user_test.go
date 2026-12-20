package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"signup/mocks"
	"signup/model"
	"strings"
	"testing"
)

func TestGetShowsPhone(t *testing.T) {
	svc := &mocks.UserService{
		FindFunc: func(ctx context.Context, id int64) (model.User, error) {
			return model.User{ID: 1, Email: "ada@example.com", Phone: "555-0142"}, nil
		},
	}
	res := httptest.NewRecorder()
	New(svc).ServeHTTP(res, httptest.NewRequest("GET", "/users/1", nil))

	if !strings.Contains(res.Body.String(), `"phone":"555-0142"`) {
		t.Fatalf("no phone number in %s", res.Body)
	}
}

func TestSignUpEmailTaken(t *testing.T) {
	svc := &mocks.UserService{
		SignUpFunc: func(ctx context.Context, u model.User) (model.User, error) {
			return model.User{}, model.ErrEmailTaken
		},
	}
	res := httptest.NewRecorder()
	body := strings.NewReader(`{"email":"ada@example.com"}`)
	New(svc).ServeHTTP(res, httptest.NewRequest("POST", "/users", body))

	if res.Code != http.StatusConflict {
		t.Fatalf("got %d, want 409", res.Code)
	}
}
