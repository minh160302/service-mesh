package logs

import (
	"fmt"

	"sidecar/internal/models"
)

// OTLP/HTTP v1/logs payload types
type otlpAnyValue struct {
	StringValue *string  `json:"stringValue,omitempty"`
	IntValue    *int64   `json:"intValue,omitempty"`
	BoolValue   *bool    `json:"boolValue,omitempty"`
	DoubleValue *float64 `json:"doubleValue,omitempty"`
}

type otlpKeyValue struct {
	Key   string       `json:"key"`
	Value otlpAnyValue `json:"value"`
}

type otlpResource struct {
	Attributes []otlpKeyValue `json:"attributes,omitempty"`
}

type otlpLogRecord struct {
	TimeUnixNano         string         `json:"timeUnixNano,omitempty"`
	ObservedTimeUnixNano string         `json:"observedTimeUnixNano,omitempty"`
	SeverityNumber       int32          `json:"severityNumber,omitempty"`
	SeverityText         string         `json:"severityText,omitempty"`
	Body                 otlpAnyValue   `json:"body,omitempty"`
	Attributes           []otlpKeyValue `json:"attributes,omitempty"`
	TraceID              string         `json:"traceId,omitempty"`
	SpanID               string         `json:"spanId,omitempty"`
}

type otlpScopeLogs struct {
	LogRecords []otlpLogRecord `json:"logRecords"`
}

type otlpResourceLogs struct {
	Resource  otlpResource    `json:"resource"`
	ScopeLogs []otlpScopeLogs `json:"scopeLogs"`
}

type otlpLogsRequest struct {
	ResourceLogs []otlpResourceLogs `json:"resourceLogs"`
}

// convertToOTLP transforms OTelLogRecord to OTLP format
func convertToOTLP(rec models.OTelLogRecord) otlpLogsRequest {
	attrs := buildAttributes(rec)
	logRecord := buildOTLPLogRecord(rec, attrs)
	resource := buildResource(rec)

	return otlpLogsRequest{
		ResourceLogs: []otlpResourceLogs{
			{
				Resource:  resource,
				ScopeLogs: []otlpScopeLogs{{LogRecords: []otlpLogRecord{logRecord}}},
			},
		},
	}
}

func buildAttributes(rec models.OTelLogRecord) []otlpKeyValue {
	return []otlpKeyValue{
		stringAttr("http.method", rec.Method),
		stringAttr("http.target", rec.Path),
		stringAttr("client.address", rec.RemoteIP),
		stringAttr("user_agent.original", rec.UserAgent),
		stringAttr("request.id", rec.RequestID),
		intAttr("http.status_code", int64(rec.Status)),
		intAttr("http.request.body.size", int64(rec.RequestBytes)),
		intAttr("http.response.body.size", int64(rec.ResponseBytes)),
		intAttr("http.server.duration_ms", rec.LatencyMillis),
	}
}

func buildOTLPLogRecord(rec models.OTelLogRecord, attrs []otlpKeyValue) otlpLogRecord {
	return otlpLogRecord{
		TimeUnixNano:         fmt.Sprintf("%d", rec.TimeEmitted.UnixNano()),
		ObservedTimeUnixNano: fmt.Sprintf("%d", rec.TimeObserved.UnixNano()),
		SeverityNumber:       rec.SeverityNumber,
		SeverityText:         rec.SeverityText,
		Body:                 otlpAnyValue{StringValue: &rec.Body},
		Attributes:           attrs,
		TraceID:              rec.TraceID,
		SpanID:               rec.SpanID,
	}
}

func buildResource(rec models.OTelLogRecord) otlpResource {
	return otlpResource{
		Attributes: []otlpKeyValue{
			stringAttr("service.name", rec.ServiceName),
			stringAttr("service.version", rec.ServiceVersion),
			stringAttr("k8s.namespace.name", rec.Namespace),
			stringAttr("k8s.pod.name", rec.PodName),
		},
	}
}

func stringAttr(k, v string) otlpKeyValue {
	return otlpKeyValue{Key: k, Value: otlpAnyValue{StringValue: &v}}
}

func intAttr(k string, v int64) otlpKeyValue {
	return otlpKeyValue{Key: k, Value: otlpAnyValue{IntValue: &v}}
}
