package proxy

import (
	"sidecar/internal/tracing"
	"testing"

	"go.opentelemetry.io/otel/propagation"
)

func TestNewReverseProxy_InvalidURL(t *testing.T) {
	tracer := tracing.Tracer{
		Propagator: propagation.TraceContext{},
	}
	if _, err := NewReverseProxy("http://%41:8080", tracer); err == nil {
		t.Fatal("expected error on invalid URL")
	}
}

func TestNewReverseProxy_ValidURL(t *testing.T) {
	tracer := tracing.Tracer{
		Propagator: propagation.TraceContext{},
	}

	p, err := NewReverseProxy("http://example.com", tracer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Transport == nil {
		t.Fatalf("expected transport to be set")
	}
}
