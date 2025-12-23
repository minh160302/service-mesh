package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"meshctl/controller/internal/sampling"
)

func TestPingHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	ping(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if msg, ok := body["message"]; !ok || msg != "ping" {
		t.Fatalf("expected message=ping, got %v", body)
	}
}

func withSamplingCfg(cfg *sampling.Config, fn func()) {
	orig := samplingCfg
	samplingCfg = cfg
	defer func() { samplingCfg = orig }()
	fn()
}

func TestGetSampling_ConfigNotLoaded(t *testing.T) {
	gin.SetMode(gin.TestMode)

	withSamplingCfg(nil, func() {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		getSampling(c)

		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
		}

		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if msg, ok := body["error"].(string); !ok || msg == "" {
			t.Fatalf("expected non-empty error message, got %v", body)
		}
	})
}

func TestGetSampling_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := &sampling.Config{
		Defaults: sampling.Defaults{Enabled: true, SampleRate: 0.25},
		Services: []sampling.ServiceConfig{{Name: "dummy"}},
	}

	withSamplingCfg(cfg, func() {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		getSampling(c)

		if w.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
		}

		var got sampling.Config
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}

		if got.Defaults.Enabled != cfg.Defaults.Enabled || got.Defaults.SampleRate != cfg.Defaults.SampleRate {
			t.Fatalf("unexpected defaults: got=%+v want=%+v", got.Defaults, cfg.Defaults)
		}
		if len(got.Services) != len(cfg.Services) || got.Services[0].Name != cfg.Services[0].Name {
			t.Fatalf("unexpected services: got=%+v want=%+v", got.Services, cfg.Services)
		}
	})
}
