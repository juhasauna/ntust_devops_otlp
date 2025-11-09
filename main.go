package main

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// initTracer sets up the OpenTelemetry tracer provider with a console exporter.
func initTracer() (func(context.Context) error, error) {
	// Create a console exporter that writes spans to stdout
	exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	if err != nil {
		return nil, err
	}

	// Create a simple trace provider with the exporter
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
	)

	// Register as global tracer provider
	otel.SetTracerProvider(tp)
	return tp.Shutdown, nil
}

func main() {
	ctx := context.Background()

	// Initialize tracer
	shutdown, err := initTracer()
	if err != nil {
		panic(err)
	}
	defer func() { _ = shutdown(ctx) }()

	tracer := otel.Tracer("example-tracer")

	// Create root span
	ctx, rootSpan := tracer.Start(ctx, "main-operation")
	fmt.Println("Started root span: main-operation")

	// // Simulate a nested span
	// func(ctx context.Context) {
	// 	_, span := tracer.Start(ctx, "child-operation")
	// 	fmt.Println("Started child span: child-operation")

	// 	time.Sleep(100 * time.Millisecond)
	// 	span.End()
	// 	fmt.Println("Ended child span.")
	// }(ctx)

	time.Sleep(50 * time.Millisecond)
	rootSpan.End()
	fmt.Println("Ended root span.")
}
