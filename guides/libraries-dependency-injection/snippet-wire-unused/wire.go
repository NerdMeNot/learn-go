//go:build wireinject

package main

import (
	"net/http"

	"github.com/google/wire"
)

// initMux is an injector: Wire reads the providers listed in wire.Build and writes
// wire_gen.go, which builds them in order. The build tag keeps this file out of the
// program; the body is never run.
func initMux() (*http.ServeMux, error) {
	wire.Build(
		NewConfig,
		NewLogger,
		NewStore,
		wire.Bind(new(Users), new(*Store)), // a Greeter needs Users; *Store is the one
		NewGreeter,
		NewMux,
		NewMetrics, // nothing needs *Metrics
	)
	return nil, nil
}
