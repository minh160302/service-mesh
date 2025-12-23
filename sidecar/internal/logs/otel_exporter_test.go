package logs

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sidecar/internal/config"
	"sidecar/internal/models"
)

func TestExporter_EmptyURLError(t *testing.T) {
	cfg := config.Config{AlloyOTLPURL: ""}
	exp := NewAlloyExporter(cfg)
	err := exp.Export(context.Background(), models.OTelLogRecord{})
	if err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("expected empty URL error, got %v", err)
	}
}

func TestExporter_SendsToServerAndChecksStatus(t *testing.T) {
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("expected application/json, got %s", r.Header.Get("Content-Type"))
		}
		b, _ := io.ReadAll(r.Body)
		gotBody = b
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := config.Config{AlloyOTLPURL: srv.URL}
	exp := NewAlloyExporter(cfg)
	rec := models.OTelLogRecord{Body: "hello", SpanID: "0000000000000000"}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := exp.Export(ctx, rec); err != nil {
		t.Fatalf("export failed: %v", err)
	}
	if len(gotBody) == 0 {
		t.Fatalf("expected body to be sent")
	}
}

func TestExporter_Non2xxIsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusBadGateway)
	}))
	defer srv.Close()

	cfg := config.Config{AlloyOTLPURL: srv.URL}
	exp := NewAlloyExporter(cfg)
	err := exp.Export(context.Background(), models.OTelLogRecord{SpanID: "0000000000000000"})
	if err == nil {
		t.Fatalf("expected error on non-2xx")
	}
}
