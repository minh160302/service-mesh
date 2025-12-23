package models

import "time"

// OTelLogRecord is a minimal, transport-agnostic representation of a log entry
// that we convert into OTLP (HTTP v1/logs) payloads for Alloy or any OpenTelemetry-compatible backend.
//
// This struct follows the OpenTelemetry Logs Data Model:
// https://opentelemetry.io/docs/specs/otel/logs/data-model/
//
// Protocol details: https://opentelemetry.io/docs/specs/otlp/#otlphttp
type OTelLogRecord struct {
	// Timestamps
	TimeObserved time.Time
	TimeEmitted  time.Time

	// Core dimensions (resource attributes in OTLP)
	ServiceName    string
	ServiceVersion string
	Namespace      string
	PodName        string

	// HTTP context (log attributes in OTLP)
	Method        string
	Path          string
	Status        int
	RequestID     string
	RemoteIP      string
	UserAgent     string
	RequestBytes  int
	ResponseBytes int
	LatencyMillis int64

	// Trace correlation
	TraceID string
	SpanID  string

	// Severity (maps to OTLP SeverityNumber and SeverityText)
	SeverityText   string
	SeverityNumber int32

	// Body is the log message; Attributes are additional key-value data
	Body       string
	Attributes map[string]any
}
