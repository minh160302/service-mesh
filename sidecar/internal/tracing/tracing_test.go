package tracing

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

var sidecarCtx = context.Background()

// newTestTracerProvider configures a TracerProvider that records finished spans
// in-memory for assertions.
func newTestTracerProvider() (*sdktrace.TracerProvider, *tracetest.SpanRecorder) {
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	return tp, recorder
}

func findAttribute(attrs []attribute.KeyValue, key string) (attribute.Value, bool) {
	for _, kv := range attrs {
		if string(kv.Key) == key {
			return kv.Value, true
		}
	}
	return attribute.Value{}, false
}

func TestExtractOrGenerateTrace_NoExistingTrace(t *testing.T) {
	otel.SetTracerProvider(sdktrace.NewTracerProvider())

	tracer := Tracer{
		Propagator: propagation.TraceContext{},
	}

	req, _ := http.NewRequest("GET", "http://example.com", nil)
	ctx := tracer.ExtractOrGenerateTrace(sidecarCtx, req)

	spanCtx := trace.SpanContextFromContext(ctx)
	if spanCtx.IsValid() {
		t.Error("expected no valid span context before tracer.Start()")
	}

	testTracer := otel.Tracer("test")
	ctx, span := testTracer.Start(ctx, "test-span")
	defer span.End()

	traceID := GetTraceID(ctx)
	spanID := GetSpanID(ctx)

	if traceID == "" {
		t.Error("expected trace ID to be set after creating span, got empty string")
	}
	if spanID == "" {
		t.Error("expected span ID to be set after creating span, got empty string")
	}
	if len(traceID) != 32 {
		t.Errorf("expected trace ID length 32, got %d", len(traceID))
	}
	if len(spanID) != 16 {
		t.Errorf("expected span ID length 16, got %d", len(spanID))
	}
}

func TestExtractOrGenerateTrace_WithExistingTrace(t *testing.T) {
	otel.SetTracerProvider(sdktrace.NewTracerProvider())

	tracer := Tracer{
		Propagator: propagation.TraceContext{},
	}

	req, _ := http.NewRequest("GET", "http://example.com", nil)

	existingTraceID := "4bf92f3577b34da6a3ce929d0e0e4736"
	existingSpanID := "00f067aa0ba902b7"
	traceparent := "00-" + existingTraceID + "-" + existingSpanID + "-01"
	req.Header.Set("traceparent", traceparent)

	ctx := tracer.ExtractOrGenerateTrace(sidecarCtx, req)

	spanCtx := trace.SpanContextFromContext(ctx)
	if !spanCtx.IsValid() {
		t.Fatal("expected valid span context after extraction")
	}

	traceID := GetTraceID(ctx)
	spanID := GetSpanID(ctx)

	if traceID != existingTraceID {
		t.Errorf("expected trace ID %s, got %s", existingTraceID, traceID)
	}

	if spanID != existingSpanID {
		t.Errorf("expected span ID %s, got %s", existingSpanID, spanID)
	}
}

func TestExtractOrGenerateTrace_WithInvalidTrace(t *testing.T) {
	otel.SetTracerProvider(sdktrace.NewTracerProvider())

	tracer := Tracer{
		Propagator: propagation.TraceContext{},
	}

	req, _ := http.NewRequest("GET", "http://example.com", nil)
	req.Header.Set("traceparent", "invalid-trace-context")

	ctx := tracer.ExtractOrGenerateTrace(sidecarCtx, req)

	spanCtx := trace.SpanContextFromContext(ctx)
	if spanCtx.IsValid() {
		t.Error("expected invalid span context with malformed traceparent")
	}

	testTracer := otel.Tracer("test")
	ctx, span := testTracer.Start(ctx, "test-span")
	defer span.End()

	traceID := GetTraceID(ctx)
	spanID := GetSpanID(ctx)

	if traceID == "" {
		t.Error("expected trace ID to be generated, got empty string")
	}
	if spanID == "" {
		t.Error("expected span ID to be generated, got empty string")
	}
	if len(traceID) != 32 {
		t.Errorf("expected trace ID length 32, got %d", len(traceID))
	}
	if len(spanID) != 16 {
		t.Errorf("expected span ID length 16, got %d", len(spanID))
	}
}

func TestInjectTrace(t *testing.T) {
	otel.SetTracerProvider(sdktrace.NewTracerProvider())

	tracer := Tracer{
		Propagator: propagation.TraceContext{},
	}

	traceID, _ := trace.TraceIDFromHex("4bf92f3577b34da6a3ce929d0e0e4736")
	spanID, _ := trace.SpanIDFromHex("00f067aa0ba902b7")

	spanCtx := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: trace.FlagsSampled,
	})

	ctx := trace.ContextWithSpanContext(context.Background(), spanCtx)

	req, _ := http.NewRequest("GET", "http://example.com", nil)

	tracer.InjectTrace(ctx, req)

	traceparent := req.Header.Get("traceparent")
	if traceparent == "" {
		t.Error("expected traceparent header to be set, got empty string")
	}

	expected := "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"
	if traceparent != expected {
		t.Errorf("expected traceparent %q, got %q", expected, traceparent)
	}
}

func TestInjectTrace_RoundTrip(t *testing.T) {
	otel.SetTracerProvider(sdktrace.NewTracerProvider())

	tracer := Tracer{
		Propagator: propagation.TraceContext{},
	}

	req1, _ := http.NewRequest("GET", "http://example.com", nil)
	req1.Header.Set("traceparent", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")

	ctx1 := tracer.ExtractOrGenerateTrace(sidecarCtx, req1)
	originalTraceID := GetTraceID(ctx1)

	if originalTraceID == "" {
		t.Fatal("failed to extract trace ID from request")
	}

	req2, _ := http.NewRequest("GET", "http://example.com", nil)
	tracer.InjectTrace(ctx1, req2)

	ctx2 := tracer.ExtractOrGenerateTrace(sidecarCtx, req2)
	extractedTraceID := GetTraceID(ctx2)

	if extractedTraceID == "" {
		t.Error("expected trace ID to be propagated, got empty string")
	}

	if originalTraceID != extractedTraceID {
		t.Errorf("trace ID not preserved: original=%s, extracted=%s", originalTraceID, extractedTraceID)
	}
}

func TestGetTraceID(t *testing.T) {
	tests := []struct {
		name     string
		setup    func() context.Context
		expected string
	}{
		{
			name: "with valid span context",
			setup: func() context.Context {
				traceID, _ := trace.TraceIDFromHex("abc123def456789012345678901234ab")
				spanID, _ := trace.SpanIDFromHex("1234567890abcdef")
				spanCtx := trace.NewSpanContext(trace.SpanContextConfig{
					TraceID: traceID,
					SpanID:  spanID,
				})
				return trace.ContextWithSpanContext(context.Background(), spanCtx)
			},
			expected: "abc123def456789012345678901234ab",
		},
		{
			name: "without span context",
			setup: func() context.Context {
				return context.Background()
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			otel.SetTracerProvider(sdktrace.NewTracerProvider())

			ctx := tt.setup()
			result := GetTraceID(ctx)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestGetSpanID(t *testing.T) {
	tests := []struct {
		name     string
		setup    func() context.Context
		expected string
	}{
		{
			name: "with valid span context",
			setup: func() context.Context {
				traceID, _ := trace.TraceIDFromHex("abc123def456789012345678901234ab")
				spanID, _ := trace.SpanIDFromHex("def4567890abcdef")
				spanCtx := trace.NewSpanContext(trace.SpanContextConfig{
					TraceID: traceID,
					SpanID:  spanID,
				})
				return trace.ContextWithSpanContext(context.Background(), spanCtx)
			},
			expected: "def4567890abcdef",
		},
		{
			name: "without span context",
			setup: func() context.Context {
				return context.Background()
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			otel.SetTracerProvider(sdktrace.NewTracerProvider())

			ctx := tt.setup()
			result := GetSpanID(ctx)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestCreateHTTPSpan_UsesRealPathAndSetsAttributes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tp, recorder := newTestTracerProvider()
	otel.SetTracerProvider(tp)

	// Build a gin.Context with a real_path override.
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest("GET", "http://example.com/api/products/123?foo=bar", nil)
	req.Header.Set("User-Agent", "test-agent")
	c.Request = req
	c.Set("real_path", "/products/123")

	ctx := context.Background()
	ctxWithSpan, span := CreateHTTPSpan(ctx, "GET", "/api/products/123", c)
	span.End()

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("expected 1 span, got %d", len(spans))
	}
	s := spans[0]

	// Span name should use the real_path value.
	if got, want := s.Name(), "GET /products/123"; got != want {
		t.Fatalf("span name = %q, want %q", got, want)
	}

	// New context should carry the same span.
	spanFromCtx := trace.SpanFromContext(ctxWithSpan)
	if spanFromCtx.SpanContext().TraceID() != s.SpanContext().TraceID() {
		t.Fatalf("context trace ID != span trace ID")
	}

	attrs := s.Attributes()
	if v, ok := findAttribute(attrs, "http.method"); !ok || v.AsString() != "GET" {
		t.Fatalf("http.method attribute = %v, ok=%v; want GET/true", v, ok)
	}
	if v, ok := findAttribute(attrs, "http.url"); !ok || v.AsString() != req.URL.String() {
		t.Fatalf("http.url attribute = %v, ok=%v; want %q/true", v, ok, req.URL.String())
	}
	if v, ok := findAttribute(attrs, "http.route"); !ok || v.AsString() != "/products/123" {
		t.Fatalf("http.route attribute = %v, ok=%v; want %q/true", v, ok, "/products/123")
	}
	if v, ok := findAttribute(attrs, "http.user_agent"); !ok || v.AsString() != "test-agent" {
		t.Fatalf("http.user_agent attribute = %v, ok=%v; want %q/true", v, ok, "test-agent")
	}
}

func TestCreateHTTPSpan_UsesPathWhenRealPathMissing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tp, recorder := newTestTracerProvider()
	otel.SetTracerProvider(tp)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest("GET", "http://example.com/api/foo", nil)
	c.Request = req

	ctx := context.Background()
	_, span := CreateHTTPSpan(ctx, "GET", "/api/foo", c)
	span.End()

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("expected 1 span, got %d", len(spans))
	}
	s := spans[0]

	if got, want := s.Name(), "GET /api/foo"; got != want {
		t.Fatalf("span name = %q, want %q", got, want)
	}
	if v, ok := findAttribute(s.Attributes(), "http.route"); !ok || v.AsString() != "/api/foo" {
		t.Fatalf("http.route attribute = %v, ok=%v; want %q/true", v, ok, "/api/foo")
	}
}

func TestFinalizeHTTPSpan_SetsErrorStatusAndAttributes(t *testing.T) {
	tp, recorder := newTestTracerProvider()
	otel.SetTracerProvider(tp)

	ctx := context.Background()
	tr := otel.Tracer("sidecar-http")
	ctx, span := tr.Start(ctx, "op")
	_ = ctx

	FinalizeHTTPSpan(span, http.StatusInternalServerError, 512)
	span.End()

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("expected 1 span, got %d", len(spans))
	}
	s := spans[0]

	if s.Status().Code != codes.Error {
		t.Fatalf("status code = %v, want %v", s.Status().Code, codes.Error)
	}

	attrs := s.Attributes()
	if v, ok := findAttribute(attrs, "http.status_code"); !ok || v.AsInt64() != int64(http.StatusInternalServerError) {
		t.Fatalf("http.status_code attribute = %v, ok=%v; want %d/true", v, ok, http.StatusInternalServerError)
	}
	if v, ok := findAttribute(attrs, "http.response_size"); !ok || v.AsInt64() != 512 {
		t.Fatalf("http.response_size attribute = %v, ok=%v; want 512/true", v, ok)
	}
}

func TestFinalizeHTTPSpan_DoesNotSetErrorStatusFor2xx(t *testing.T) {
	tp, recorder := newTestTracerProvider()
	otel.SetTracerProvider(tp)

	ctx := context.Background()
	tr := otel.Tracer("sidecar-http")
	ctx, span := tr.Start(ctx, "op")
	_ = ctx

	FinalizeHTTPSpan(span, http.StatusOK, 0)
	span.End()

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("expected 1 span, got %d", len(spans))
	}
	s := spans[0]

	if s.Status().Code != codes.Unset {
		t.Fatalf("status code = %v, want %v", s.Status().Code, codes.Unset)
	}
}
