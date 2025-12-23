package logs

import (
	"testing"
	"time"

	"sidecar/internal/models"
)

func TestConvertToOTLP_MapsFields(t *testing.T) {
	now := time.Unix(1, 234000000) // 1.234s
	rec := models.OTelLogRecord{
		TimeObserved:   now,
		TimeEmitted:    now,
		ServiceName:    "svc",
		ServiceVersion: "v1",
		Namespace:      "ns",
		PodName:        "pod",
		Method:         "GET",
		Path:           "/foo/:id",
		Status:         201,
		RequestID:      "rid",
		RemoteIP:       "1.2.3.4",
		UserAgent:      "ua",
		RequestBytes:   10,
		ResponseBytes:  20,
		LatencyMillis:  123,
		TraceID:        "trace",
		SpanID:         "0000000000000000",
		SeverityText:   "INFO",
		SeverityNumber: 9,
		Body:           "ok",
	}
	out := convertToOTLP(rec)
	if len(out.ResourceLogs) != 1 || len(out.ResourceLogs[0].ScopeLogs) != 1 || len(out.ResourceLogs[0].ScopeLogs[0].LogRecords) != 1 {
		t.Fatalf("unexpected nesting: %+v", out)
	}
	lr := out.ResourceLogs[0].ScopeLogs[0].LogRecords[0]
	if lr.SeverityText != "INFO" || lr.SeverityNumber != 9 || lr.TraceID != "trace" || lr.SpanID != "0000000000000000" {
		t.Fatalf("unexpected log record: %+v", lr)
	}
	// Check a couple of attributes exist
	foundMethod := false
	foundStatus := false
	for _, kv := range lr.Attributes {
		if kv.Key == "http.method" && kv.Value.StringValue != nil && *kv.Value.StringValue == "GET" {
			foundMethod = true
		}
		if kv.Key == "http.status_code" && kv.Value.IntValue != nil && *kv.Value.IntValue == 201 {
			foundStatus = true
		}
	}
	if !foundMethod || !foundStatus {
		t.Fatalf("expected http.method and http.status_code in attributes: %+v", lr.Attributes)
	}
	// Resource attributes check
	res := out.ResourceLogs[0].Resource.Attributes
	check := map[string]bool{"service.name": false, "k8s.namespace.name": false}
	for _, kv := range res {
		if kv.Key == "service.name" && kv.Value.StringValue != nil && *kv.Value.StringValue == "svc" {
			check["service.name"] = true
		}
		if kv.Key == "k8s.namespace.name" && kv.Value.StringValue != nil && *kv.Value.StringValue == "ns" {
			check["k8s.namespace.name"] = true
		}
	}
	for k, ok := range check {
		if !ok {
			t.Fatalf("missing resource key %s", k)
		}
	}
}
