package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"

	"go.uber.org/fx"
)

// NewServer is the one constructor written for fx: it registers start and stop hooks on
// the application's lifecycle instead of starting the server itself.
func NewServer(lc fx.Lifecycle, mux *http.ServeMux) *httptest.Server {
	srv := httptest.NewUnstartedServer(mux)
	lc.Append(fx.StartStopHook(srv.Start, srv.Close))
	return srv
}

func main() {
	var srv *httptest.Server
	app := fx.New(
		fx.Provide(
			NewConfig,
			NewLogger,
			fx.Annotate(NewStore, fx.As(new(Users))), // a Greeter needs Users
			NewGreeter,
			NewMux,
			NewServer,
		),
		fx.Populate(&srv), // ask for the server, so fx builds it and everything it needs
	)

	ctx := context.Background()
	if err := app.Start(ctx); err != nil {
		os.Exit(1) // fx has already logged the error
	}
	demo(srv.URL)
	if err := app.Stop(ctx); err != nil {
		os.Exit(1)
	}
}
