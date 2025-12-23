package logs

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"

	"sidecar/internal/config"
	"sidecar/internal/models"
	"sidecar/internal/tracing"
)

const (
	severityNumberInfo  int32  = 9
	severityTextInfo    string = "INFO"
	severityNumberError int32  = 17
	severityTextError   string = "ERROR"
	statusServerError          = 500
)

// buildLogRecord constructs an OTel-style log record (pure; no I/O).
func buildLogRecord(
	cfg config.Config,
	c *gin.Context,
	status int,
	responseSize int,
	reqBytes int,
	end time.Time,
	latency time.Duration,
	remoteIP string,
	routePath string,
	ctx context.Context,
) models.OTelLogRecord {
	rec := models.OTelLogRecord{
		TimeObserved: end,
		TimeEmitted:  end,

		// Resource identity
		ServiceName:    cfg.ServiceName,
		ServiceVersion: cfg.ServiceVersion,
		Namespace:      cfg.Namespace,
		PodName:        cfg.PodName,

		// HTTP context
		Method:        c.Request.Method,
		Path:          routePath,
		Status:        status,
		RequestID:     c.Writer.Header().Get("X-Request-Id"),
		RemoteIP:      remoteIP,
		UserAgent:     c.Request.UserAgent(),
		RequestBytes:  reqBytes,
		ResponseBytes: responseSize,
		LatencyMillis: latency.Milliseconds(),

		// Get trace/span from OpenTelemetry context
		TraceID: tracing.GetTraceID(ctx),
		SpanID:  tracing.GetSpanID(ctx),

		// Severity derived from status
		SeverityText:   severityTextInfo,
		SeverityNumber: severityNumberInfo,

		Body:       "http request completed",
		Attributes: map[string]any{},
	}

	if rec.Status >= statusServerError {
		rec.SeverityText = severityTextError
		rec.SeverityNumber = severityNumberError
	}

	return rec
}