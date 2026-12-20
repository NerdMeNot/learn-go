// Two ways to lose every span without an error: a tracer from the global provider before
// one is set, and a batching provider that is never shut down.
package main

import (
	"context"
	"fmt"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func main() {
	ctx := context.Background()

	// 1. otel.Tracer before otel.SetTracerProvider: the global provider is a no-op.
	_, span := otel.Tracer("example.com/books").Start(ctx, "before SetTracerProvider")
	fmt.Println("span recording:", span.IsRecording())
	span.End()

	// 2. WithBatcher, the processor the docs recommend for production, exports in the
	// background. A program that returns without Shutdown loses what is still queued.
	exp, _ := stdouttrace.New(stdouttrace.WithWriter(os.Stdout), stdouttrace.WithoutTimestamps())
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exp))
	otel.SetTracerProvider(tp)
	_, span = otel.Tracer("example.com/books").Start(ctx, "never exported")
	fmt.Println("span recording:", span.IsRecording())
	span.End()
	fmt.Println("main returns without tp.Shutdown(ctx)")
}
