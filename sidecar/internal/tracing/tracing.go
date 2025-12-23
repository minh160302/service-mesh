package tracing

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

type Tracer struct {
	Propagator propagation.TraceContext
}

func (t *Tracer) ExtractOrGenerateTrace(sidecarCtx context.Context, req *http.Request) context.Context {
	ctx := t.Propagator.Extract(sidecarCtx, propagation.HeaderCarrier(req.Header))

	spanCtx := trace.SpanContextFromContext(ctx)
	if spanCtx.IsValid() {
		log.Printf("DEBUG: Extracted trace ID: %s", spanCtx.TraceID().String())
	} else {
		log.Printf("DEBUG: No trace context found in request headers")
	}

	return ctx
}

func (t *Tracer) InjectTrace(ctx context.Context, req *http.Request) {
	t.Propagator.Inject(ctx, propagation.HeaderCarrier(req.Header))

	if req.Header.Get("traceparent") == "" {
		spanCtx := trace.SpanContextFromContext(ctx)
		if spanCtx.IsValid() {
			traceID := spanCtx.TraceID().String()
			spanID := spanCtx.SpanID().String()
			traceparent := "00-" + traceID + "-" + spanID + "-01"
			req.Header.Set("traceparent", traceparent)
			log.Printf("DEBUG: Fallback - manually set traceparent: %s", traceparent)
		}
	}

	log.Printf("DEBUG: Injected trace - traceparent: %s", req.Header.Get("traceparent"))
}

func GetTraceID(ctx context.Context) string {
	spanCtx := trace.SpanContextFromContext(ctx)
	if spanCtx.IsValid() {
		return spanCtx.TraceID().String()
	}
	return ""
}

func GetSpanID(ctx context.Context) string {
	spanCtx := trace.SpanContextFromContext(ctx)
	if spanCtx.IsValid() {
		return spanCtx.SpanID().String()
	}
	return ""
}

//nolint:spancheck
func CreateHTTPSpan(ctx context.Context, method, path string, c *gin.Context) (context.Context, trace.Span) {
	tracer := otel.Tracer("sidecar-http")

	realPath := path
	if rp, exists := c.Get("real_path"); exists {
		if rpStr, ok := rp.(string); ok {
			realPath = rpStr
		}
	}

	ctx, span := tracer.Start(ctx, fmt.Sprintf("%s %s", method, realPath))

	spanCtx := span.SpanContext()
	log.Printf("DEBUG: Created span - TraceID: %s, SpanID: %s",
		spanCtx.TraceID().String(),
		spanCtx.SpanID().String())

	span.SetAttributes(
		attribute.String("http.method", method),
		attribute.String("http.url", c.Request.URL.String()),
		attribute.String("http.route", realPath),
		attribute.String("http.user_agent", c.Request.UserAgent()),
	)

	return ctx, span
}

func FinalizeHTTPSpan(span trace.Span, status int, responseSize int) {
	span.SetAttributes(
		attribute.Int("http.status_code", status),
		attribute.Int64("http.response_size", int64(responseSize)),
	)

	if status >= http.StatusBadRequest {
		span.SetStatus(codes.Error, fmt.Sprintf("HTTP %d", status))
	}
}