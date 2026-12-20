package main

import (
	"log/slog"
	"net/http"
	"net/http/httptest"

	"github.com/samber/do/v2"
)

func main() {
	i := do.New()
	// Each provider is a func(do.Injector) (T, error) that asks the injector for what it needs.
	do.ProvideValue(i, NewConfig())
	do.ProvideValue(i, NewLogger())
	do.Provide(i, func(i do.Injector) (*Store, error) {
		return NewStore(do.MustInvoke[*slog.Logger](i))
	})
	do.MustAs[*Store, Users](i) // a Greeter needs Users; *Store is the one
	do.Provide(i, func(i do.Injector) (*Greeter, error) {
		return NewGreeter(do.MustInvoke[Config](i), do.MustInvoke[Users](i)), nil
	})
	do.Provide(i, func(i do.Injector) (*http.ServeMux, error) {
		return NewMux(do.MustInvoke[*Greeter](i), do.MustInvoke[*slog.Logger](i)), nil
	})

	mux := do.MustInvoke[*http.ServeMux](i) // builds the services it needs, once each
	srv := httptest.NewServer(mux)
	defer srv.Close()
	demo(srv.URL)
}
