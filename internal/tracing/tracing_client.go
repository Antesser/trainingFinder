package tracing

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func NewProvider(ctx context.Context, grpcAddr, serviceName string) (*sdktrace.TracerProvider, error) {
	// Отправляет spans в Jaeger по OTLP/gRPC.
	exporter, err := otlptracegrpc.New(
		ctx,
		otlptracegrpc.WithEndpoint(grpcAddr),
		otlptracegrpc.WithInsecure(), // Без TLS для локального Jaeger.
	)
	if err != nil {
		return nil, fmt.Errorf("creating trace exporter: %w", err)
	}

	// Описывает приложение, которое создаёт spans.
	res := resource.NewSchemaless(
		attribute.String("service.name", "trainingFinder"),
	)

	provider := sdktrace.NewTracerProvider(
		sdktrace.WithResource(res),

		// Записываем все новые трейсы.
		// Если есть родитель — следуем его решению о sampling.
		sdktrace.WithSampler(
			sdktrace.ParentBased(sdktrace.AlwaysSample()),
		),

		// Создаёт очередь и фоновую отправку spans.
		// Эти значения совпадают со стандартными.
		sdktrace.WithBatcher(
			exporter,
			sdktrace.WithMaxExportBatchSize(512),
			sdktrace.WithBatchTimeout(5*time.Second),
		),
	)

	// Делает provider доступным для otel.Tracer(...).
	otel.SetTracerProvider(provider)

	// Позволяет передавать trace context между сервисами.
	otel.SetTextMapPropagator(propagation.TraceContext{})

	return provider, nil
}