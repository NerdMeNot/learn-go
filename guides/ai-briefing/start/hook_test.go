package hook

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	s := &Sender{Client: srv.Client()}
	if err := s.Send(srv.URL, []byte(`{"event":"paid"}`)); err != nil {
		t.Fatalf("Send: %v", err)
	}
}

func TestSendNon2xxIsAnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	s := &Sender{Client: srv.Client()}
	if err := s.Send(srv.URL, []byte(`{}`)); err == nil {
		t.Fatal("want an error for a 400, got nil")
	}
}
