// OpenTelemetry's three signals, exported to stdout so the program runs offline: a trace
// (a span with a child), a counter and a histogram, and a log record from slog through
// the otelslog bridge. In production the stdout exporters are swapped for OTLP ones.
package main

import (
	"context"
	"log/slog"
	"os"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/stdout/stdoutlog"
	"go.opentelemetry.io/otel/exporters/stdout/stdoutmetric"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/metric"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
	"go.opentelemetry.io/otel/trace"
)

// fixedIDs replaces the random trace and span ids, so this page's output is the same on
// every run. Leave the default generator in real programs.
type fixedIDs struct{ next byte }

func (g *fixedIDs) NewIDs(ctx context.Context) (trace.TraceID, trace.SpanID) {
	return trace.TraceID{0x4b, 0xf9, 15: 0x01}, g.NewSpanID(ctx, trace.TraceID{})
}

func (g *fixedIDs) NewSpanID(context.Context, trace.TraceID) trace.SpanID {
	g.next++
	return trace.SpanID{0x00, 0xf0, 7: g.next}
}

func main() {
	ctx := context.Background()
	res := resource.NewSchemaless(semconv.ServiceName("books"))

	// Each exporter: one JSON document per batch, timestamps left out for the same reason.
	spans, _ := stdouttrace.New(stdouttrace.WithWriter(os.Stdout), stdouttrace.WithoutTimestamps())
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(spans), sdktrace.WithResource(res),
		sdktrace.WithIDGenerator(&fixedIDs{}))

	metrics, _ := stdoutmetric.New(stdoutmetric.WithWriter(os.Stdout), stdoutmetric.WithoutTimestamps())
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metrics)),
		sdkmetric.WithResource(res))

	logs, _ := stdoutlog.New(stdoutlog.WithWriter(os.Stdout), stdoutlog.WithoutTimestamps())
	lp := sdklog.NewLoggerProvider(sdklog.WithProcessor(sdklog.NewSimpleProcessor(logs)),
		sdklog.WithResource(res))

	tracer := tp.Tracer("example.com/books")
	meter := mp.Meter("example.com/books")
	log := slog.New(otelslog.NewHandler("example.com/books", otelslog.WithLoggerProvider(lp)))

	requests, _ := meter.Int64Counter("http.server.requests", metric.WithDescription("Requests served."))
	duration, _ := meter.Float64Histogram("http.server.duration", metric.WithUnit("ms"),
		metric.WithExplicitBucketBoundaries(10, 50, 100))

	// One request: a span, a child span for the database call, a log line inside it.
	ctx, span := tracer.Start(ctx, "GET /books/{id}", trace.WithAttributes(attribute.String("book.id", "1")))
	_, db := tracer.Start(ctx, "SELECT books")
	db.End()
	log.InfoContext(ctx, "book found", "id", 1)
	span.End()

	route := metric.WithAttributes(attribute.String("route", "/books/{id}"))
	requests.Add(ctx, 1, route)
	requests.Add(ctx, 1, route)
	duration.Record(ctx, 12, route)
	duration.Record(ctx, 70, route)

	// Shutdown flushes: the metric reader exports here.
	for _, shutdown := range []func(context.Context) error{tp.Shutdown, lp.Shutdown, mp.Shutdown} {
		if err := shutdown(ctx); err != nil {
			panic(err)
		}
	}
}
