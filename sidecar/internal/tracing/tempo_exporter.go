package tracing

import (
	"context"
	"log"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
)

// SetupTempoTracing initializes OpenTelemetry tracing with Tempo exporter
func SetupTempoTracing(tempoURL, serviceName, serviceVersion, namespace, podName string, sidecarCtx context.Context) error {
	log.Printf("DEBUG: Creating OTLP exporter for URL: %s", tempoURL)

	exporter, err := otlptracehttp.New(sidecarCtx,
		otlptracehttp.WithEndpoint(tempoURL),
		otlptracehttp.WithURLPath("/v1/traces"),
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		return err
	}

	res, err := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion(serviceVersion),
			semconv.K8SNamespaceName(namespace),
			semconv.K8SPodName(podName),
		),
	)
	if err != nil {
		return err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)

	otel.SetTracerProvider(tp)
	log.Printf("DEBUG: Tempo tracing setup successful")
	return nil
}