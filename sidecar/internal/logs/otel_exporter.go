package logs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"sidecar/internal/config"
	"sidecar/internal/models"
)

// LogExporter defines the interface for sending log records to observability backends.
// Implementations handle protocol-specific details (OTLP, Loki, etc.).
type LogExporter interface {
	Export(ctx context.Context, rec models.OTelLogRecord) error
}

// AlloyExporter sends log records to Grafana Alloy using OTLP/HTTP JSON protocol.
// It converts our internal log model to OTLP format and POSTs to the configured endpoint.
type AlloyExporter struct {
	client    *http.Client
	otlpURL   string
	userAgent string
}

var httpClientTimeout = 5 * time.Second

func NewAlloyExporter(cfg config.Config) *AlloyExporter {
	return &AlloyExporter{
		client: &http.Client{
			Timeout: httpClientTimeout,
		},
		otlpURL:   cfg.AlloyOTLPURL,
		userAgent: "meshctl-otlp-logger/1.0",
	}
}

// Export sends log record to Alloy via OTLP/HTTP
func (a *AlloyExporter) Export(ctx context.Context, rec models.OTelLogRecord) error {
	if a.otlpURL == "" {
		return errors.New("alloy OTLP URL is empty")
	}

	payload := convertToOTLP(rec)
	body, err := encodePayload(payload)
	if err != nil {
		return err
	}

	// debug payload
	log.Printf("DEBUG: Sending to Alloy: %s", string(body))

	return a.sendRequest(ctx, body)
}

func (a *AlloyExporter) sendRequest(ctx context.Context, body []byte) error {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		a.otlpURL,
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", a.userAgent)

	resp, err := a.client.Do(req)
	if err != nil {
		return fmt.Errorf("send otlp logs: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("otlp logs non-2xx: %s", resp.Status)
	}
	return nil
}

func encodePayload(payload otlpLogsRequest) ([]byte, error) {
	buf := &bytes.Buffer{}
	if err := json.NewEncoder(buf).Encode(payload); err != nil {
		return nil, fmt.Errorf("encode otlp logs: %w", err)
	}
	return buf.Bytes(), nil
}
