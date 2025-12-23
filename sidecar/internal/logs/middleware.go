package logs

import (
	"context"
	"net"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"sidecar/internal/config"
	"sidecar/internal/metrics"
	"sidecar/internal/models"
	"sidecar/internal/tracing"
)

const logExportTimeout = 3 * time.Second

// responseCapture wraps gin.ResponseWriter to capture response size
type responseCapture struct {
	gin.ResponseWriter
	size int
}

func (r *responseCapture) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.size += n
	return n, err
}

// LoggingMiddleware captures HTTP traffic and emits OTel-style logs.
func LoggingMiddleware(cfg config.Config, exporter LogExporter, tracer tracing.Tracer, sidecarCtx context.Context, sampler *Sampler) gin.HandlerFunc {
	return func(c *gin.Context) {
		if shouldSkipLogging(c.Request.URL.Path) {
			c.Next()
			return
		}

		// Route template to reduce cardinality; fallback to raw path
		var path string
		if realPath, exists := c.Get("real_path"); exists {
			path = realPath.(string)
		} else {
			path = c.Request.URL.Path
		}

		start := time.Now().UTC()

		// Extract or generate trace context
		ctx := tracer.ExtractOrGenerateTrace(sidecarCtx, c.Request)

		// Init tracing span
		ctx, span := tracing.CreateHTTPSpan(ctx, c.Request.Method, path, c)
		defer span.End()

		c.Request = c.Request.WithContext(ctx)

		// Wrap response writer to capture size only
		capture := &responseCapture{ResponseWriter: c.Writer}
		c.Writer = capture

		// Request size (bytes), if known
		reqBytes := 0
		if c.Request.ContentLength > 0 {
			reqBytes = int(c.Request.ContentLength)
		}

		// Inject trace context into request to the application container
		tracer.InjectTrace(ctx, c.Request)

		// Process request
		c.Next()

		// Timing & status
		end := time.Now().UTC()
		latency := end.Sub(start)
		status := c.Writer.Status()

		tracing.FinalizeHTTPSpan(span, status, capture.size)

		// Build minimal OTel-style record
		rec := buildLogRecord(cfg, c, status, capture.size, reqBytes, end, latency, clientIP(c), path, ctx)

		// Core request metrics
		metrics.ObserveRequest(cfg.ServiceName, cfg.PodName, cfg.Namespace, rec.Method, path, rec.Status, latency.Seconds(), float64(reqBytes), float64(capture.size))

		// Export log only if sampler allows
		if sampler == nil || sampler.ShouldLog(rec.Method, path, rec.Status) {
			exportLogAsync(ctx, exporter, rec)
		}
	}
}

func exportLogAsync(ctx context.Context, exporter LogExporter, rec models.OTelLogRecord) {
	ctx, cancel := context.WithTimeout(ctx, logExportTimeout)
	defer cancel()
	_ = exporter.Export(ctx, rec)
}

func clientIP(c *gin.Context) string {
	if xff := c.Request.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	if ip, _, err := net.SplitHostPort(strings.TrimSpace(c.Request.RemoteAddr)); err == nil {
		return ip
	}
	return c.ClientIP()
}

// Exclude the core routes from logging.
func shouldSkipLogging(path string) bool {
	coreRoutes := []string{
		"/health",
		"/healthz",
		"/readyz",
		"/metrics",
	}
	return slices.Contains(coreRoutes, path)
}
