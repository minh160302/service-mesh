package logs

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"

	"sidecar/internal/config"
	"sidecar/internal/tracing"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func newGinContext(method, path string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(method, path, nil)
	c.Request = req
	return c, w
}

func TestBuildLogRecord_InfoAndErrorSeverity(t *testing.T) {
	// Ensure OTel spans are real
	otel.SetTracerProvider(sdktrace.NewTracerProvider())

	tracer := tracing.Tracer{
		Propagator: propagation.TraceContext{},
	}
	sidecarCtx := context.Background()
	cfg := config.Config{
		ServiceName:    "svc",
		ServiceVersion: "v1",
		Namespace:      "ns",
		PodName:        "pod",
	}

	c, _ := newGinContext("GET", "/x/1")

	// Extract trace context
	ctx := tracer.ExtractOrGenerateTrace(sidecarCtx, c.Request)

	// Create actual span (required for TraceID/SpanID to exist)
	otelTracer := otel.Tracer("test")
	ctx, span := otelTracer.Start(ctx, "test-span")
	defer span.End()

	start := time.Now().UTC()
	end := start.Add(50 * time.Millisecond)
	lat := end.Sub(start)

	// Route fallback: FullPath() empty → use raw path
	rec := buildLogRecord(cfg, c, 200, 123, 45, end, lat, "1.2.3.4", c.FullPath(), ctx)
	if rec.Path == "" {
		rec = buildLogRecord(cfg, c, 200, 123, 45, end, lat, "1.2.3.4", c.Request.URL.Path, ctx)
	}

	if rec.Status != 200 || rec.SeverityText != "INFO" || rec.SeverityNumber != 9 {
		t.Fatalf("unexpected INFO rec: %+v", rec)
	}

	if rec.TraceID == "" || rec.SpanID == "" {
		t.Fatalf("trace/span should not be empty")
	}

	// Error severity (>=500)
	recErr := buildLogRecord(cfg, c, 503, 0, 0, end, lat, "1.2.3.4", c.Request.URL.Path, ctx)
	if recErr.SeverityText != "ERROR" || recErr.SeverityNumber != 17 {
		t.Fatalf("unexpected ERROR rec: %+v", recErr)
	}
}
