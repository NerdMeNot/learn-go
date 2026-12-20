package main

import (
	"fmt"
	"log/slog"

	"go.uber.org/fx"
)

// Metrics registers itself somewhere when it is built: a side effect the program relies on.
type Metrics struct{}

func NewMetrics(log *slog.Logger) *Metrics {
	log.Info("metrics registered")
	return &Metrics{}
}

func main() {
	fmt.Println("1. Provide only:")
	app := fx.New(fx.NopLogger, fx.Provide(NewLogger, NewMetrics))
	fmt.Println("   err:", app.Err())

	fmt.Println("2. Provide, and Invoke a function that takes *Metrics:")
	app = fx.New(fx.NopLogger, fx.Provide(NewLogger, NewMetrics), fx.Invoke(func(*Metrics) {}))
	fmt.Println("   err:", app.Err())
}
