package logs

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// helper for *float64 literals
func floatPtr(f float64) *float64 { return &f }

func Test_buildSampler_UsesGlobalDefaults_WhenServiceMissing(t *testing.T) {
	cfg := SamplingConfig{
		Defaults: SamplingDefaults{Enabled: true, SampleRate: 0.25},
		Services: []SamplingService{{Name: "other"}},
	}

	s := buildSampler(cfg, "svc")

	if !s.enabled {
		t.Fatalf("expected sampler enabled")
	}
	if s.defaultRate != 0.25 {
		t.Fatalf("defaultRate = %v, want 0.25", s.defaultRate)
	}
	if len(s.rules) != 0 {
		t.Fatalf("expected no rules, got %d", len(s.rules))
	}
}

func Test_buildSampler_UsesServiceSampleRate_AsDefault(t *testing.T) {
	cfg := SamplingConfig{
		Defaults: SamplingDefaults{Enabled: true, SampleRate: 0.10},
		Services: []SamplingService{{
			Name:       "svc",
			SampleRate: floatPtr(0.05),
		}},
	}

	s := buildSampler(cfg, "svc")

	if !s.enabled {
		t.Fatalf("expected sampler enabled")
	}
	if s.defaultRate != 0.05 {
		t.Fatalf("defaultRate = %v, want 0.05", s.defaultRate)
	}
}

func Test_buildSampler_BuildsRouteRules_WithOverrides(t *testing.T) {
	cfg := SamplingConfig{
		Defaults: SamplingDefaults{Enabled: true, SampleRate: 0.10},
		Services: []SamplingService{{
			Name:       "svc",
			SampleRate: floatPtr(0.05),
			Routes: []SamplingRoute{
				{Path: "/foo/*", Methods: []string{"get"}},                           // uses service-level rate 0.05
				{Path: "/bar", Methods: []string{"POST"}, SampleRate: floatPtr(0.7)}, // overrides to 0.7
			},
		}},
	}

	s := buildSampler(cfg, "svc")

	if got := len(s.rules); got != 2 {
		t.Fatalf("expected 2 rules, got %d", got)
	}

	r0 := s.rules[0]
	if r0.pattern != "/foo/*" {
		t.Fatalf("rule0.pattern = %q, want %q", r0.pattern, "/foo/*")
	}
	if len(r0.methods) != 1 || r0.methods[0] != "GET" { // normalized to upper-case
		t.Fatalf("rule0.methods = %#v, want [GET]", r0.methods)
	}
	if r0.rate != 0.05 {
		t.Fatalf("rule0.rate = %v, want 0.05", r0.rate)
	}

	r1 := s.rules[1]
	if r1.pattern != "/bar" {
		t.Fatalf("rule1.pattern = %q, want %q", r1.pattern, "/bar")
	}
	if len(r1.methods) != 1 || r1.methods[0] != "POST" {
		t.Fatalf("rule1.methods = %#v, want [POST]", r1.methods)
	}
	if r1.rate != 0.7 {
		t.Fatalf("rule1.rate = %v, want 0.7", r1.rate)
	}
}

func Test_ShouldLog_DisabledSampler(t *testing.T) {
	s := &Sampler{
		enabled:     false,
		defaultRate: 1.0,
		randFn: func() float64 {
			t.Fatalf("randFn should not be called when sampler is disabled")
			return 0
		},
	}

	if s.ShouldLog("GET", "/foo", 200) {
		t.Fatalf("expected ShouldLog to return false when disabled")
	}
}

func Test_ShouldLog_UsesDefaultRate_WhenNoRules(t *testing.T) {
	s := &Sampler{
		enabled:     true,
		defaultRate: 0.3,
	}

	s.randFn = func() float64 { return 0.2 }
	if !s.ShouldLog("GET", "/foo", 200) { // 0.2 < 0.3
		t.Fatalf("expected log decision to be true when rand < defaultRate")
	}

	s.randFn = func() float64 { return 0.5 }
	if s.ShouldLog("GET", "/foo", 200) { // 0.5 > 0.3
		t.Fatalf("expected log decision to be false when rand > defaultRate")
	}
}

func Test_ShouldLog_UsesRouteRate_OnMatchAndFallsBackOnDefault(t *testing.T) {
	s := &Sampler{
		enabled:     true,
		defaultRate: 0.1,
		rules: []routeRule{{
			pattern: "/foo/*",
			methods: []string{"GET"},
			rate:    0.8,
		}},
	}

	// Matching method + path uses route rate (0.8)
	s.randFn = func() float64 { return 0.7 }
	if !s.ShouldLog("GET", "/foo/x", 200) { // 0.7 < 0.8
		t.Fatalf("expected log decision to be true for matching route with high rate")
	}

	s.randFn = func() float64 { return 0.9 }
	if s.ShouldLog("GET", "/foo/x", 200) { // 0.9 > 0.8
		t.Fatalf("expected log decision to be false when rand > route rate")
	}

	// Non-matching method falls back to default rate (0.1)
	s.randFn = func() float64 { return 0.15 } // > 0.1
	if s.ShouldLog("POST", "/foo/x", 200) {
		t.Fatalf("expected log decision to be false when rand > defaultRate for non-matching method")
	}

	s.randFn = func() float64 { return 0.05 } // < 0.1
	if !s.ShouldLog("POST", "/foo/x", 200) {
		t.Fatalf("expected log decision to be true when rand < defaultRate for non-matching method")
	}
}

func Test_matchPath_APIPrefixAndWildcard(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		path    string
		want    bool
	}{
		{"wildcard_with_api_prefix", "/products/*", "/api/products/123", true},
		{"wildcard_without_api_prefix", "/products/*", "/products/123", true},
		{"wildcard_no_match", "/products/*", "/other", false},
		{"exact_match_api_prefix", "/foo", "/api/foo", true},
		{"exact_match_no_prefix", "/foo", "/foo", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := matchPath(tt.pattern, tt.path); got != tt.want {
				t.Errorf("matchPath(%q, %q) = %v, want %v", tt.pattern, tt.path, got, tt.want)
			}
		})
	}
}

func Test_NewSamplerFromController_Success(t *testing.T) {
	// Minimal JSON config with a service-level override.
	const body = `{"defaults":{"enabled":true,"sample_rate":0.1},"services":[{"name":"svc","sample_rate":0.05}]}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	s, err := NewSamplerFromController(srv.URL, "svc")
	if err != nil {
		t.Fatalf("NewSamplerFromController returned error: %v", err)
	}
	if s == nil {
		t.Fatalf("expected non-nil sampler")
	}
	if !s.enabled {
		t.Fatalf("expected sampler enabled")
	}
	if s.defaultRate != 0.05 {
		t.Fatalf("defaultRate = %v, want 0.05", s.defaultRate)
	}
}

func Test_NewSamplerFromController_Non2xxStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	if _, err := NewSamplerFromController(srv.URL, "svc"); err == nil {
		t.Fatalf("expected error for non-2xx status")
	}
}

func Test_NewSamplerFromController_EmptyURL(t *testing.T) {
	if _, err := NewSamplerFromController("", "svc"); err == nil {
		t.Fatalf("expected error for empty URL")
	}
}
