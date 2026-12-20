package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
)

// The application every version on the page wires together: a configuration, a logger,
// a user store, a greeter that needs the config and the store, and the HTTP handler that
// needs the greeter and the logger. Every constructor takes what it needs as parameters.

type Config struct {
	Greeting string
}

func NewConfig() Config {
	greeting := os.Getenv("GREETING")
	if greeting == "" {
		greeting = "Hello"
	}
	return Config{Greeting: greeting}
}

// NewLogger logs to stdout without timestamps, so the output is the same on every run.
func NewLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{}
			}
			return a
		},
	}))
}

// Users is what the greeter needs from a store: an interface, so a test can pass a fake.
type Users interface {
	Name(id int) (string, error)
}

var ErrNoUser = errors.New("no such user")

type Store struct {
	names map[int]string
}

func NewStore(log *slog.Logger) (*Store, error) {
	s := &Store{names: map[int]string{1: "Ada", 2: "Grace"}}
	log.Info("store ready", "users", len(s.names))
	return s, nil
}

func (s *Store) Name(id int) (string, error) {
	n, ok := s.names[id]
	if !ok {
		return "", fmt.Errorf("user %d: %w", id, ErrNoUser)
	}
	return n, nil
}

type Greeter struct {
	cfg   Config
	users Users
}

func NewGreeter(cfg Config, users Users) *Greeter {
	return &Greeter{cfg: cfg, users: users}
}

func (g *Greeter) Greet(id int) (string, error) {
	name, err := g.users.Name(id)
	if err != nil {
		return "", err
	}
	return g.cfg.Greeting + ", " + name + "!", nil
}

func NewMux(g *Greeter, log *slog.Logger) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /greet/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "bad id", http.StatusBadRequest)
			return
		}
		msg, err := g.Greet(id)
		if errors.Is(err, ErrNoUser) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		log.Info("greeted", "id", id)
		fmt.Fprintln(w, msg)
	})
	return mux
}
