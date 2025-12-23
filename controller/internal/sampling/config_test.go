package sampling

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func floatPtr(v float64) *float64 { return &v }

func TestDefaultsValidate_ValidBoundaryValues(t *testing.T) {
	tests := []Defaults{
		{Enabled: true, SampleRate: 0.0},
		{Enabled: false, SampleRate: 1.0},
		{Enabled: true, SampleRate: 0.5},
	}

	for i, d := range tests {
		if err := d.Validate(); err != nil {
			t.Fatalf("case %d: expected no error, got %v", i, err)
		}
	}
}

func TestDefaultsValidate_InvalidOutOfRange(t *testing.T) {
	if err := (Defaults{SampleRate: -0.1}).Validate(); err == nil {
		t.Fatalf("expected error for negative sample_rate, got nil")
	}
	if err := (Defaults{SampleRate: 1.1}).Validate(); err == nil {
		t.Fatalf("expected error for sample_rate > 1, got nil")
	}
}

func TestServiceConfigValidate_RequiresName(t *testing.T) {
	svc := ServiceConfig{}
	if err := svc.Validate(); err == nil || !strings.Contains(err.Error(), "name is required") {
		t.Fatalf("expected name-required error, got %v", err)
	}
}

func TestServiceConfigValidate_InvalidSampleRate(t *testing.T) {
	svc := ServiceConfig{
		Name:       "dummy",
		SampleRate: floatPtr(1.5),
	}
	if err := svc.Validate(); err == nil || !strings.Contains(err.Error(), "sample_rate must be between 0.0 and 1.0") {
		t.Fatalf("expected sample_rate range error, got %v", err)
	}
}

func TestServiceConfigValidate_PropagatesRouteErrors(t *testing.T) {
	svc := ServiceConfig{
		Name: "dummy",
		Routes: []RouteConfig{
			{Path: "", SampleRate: floatPtr(0.5)},
		},
	}
	if err := svc.Validate(); err == nil || !strings.Contains(err.Error(), "route[0]") {
		t.Fatalf("expected route[0] error, got %v", err)
	}
}

func TestRouteConfigValidate_ValidAndInvalid(t *testing.T) {
	valid := RouteConfig{Path: "/products/*", Methods: []string{"GET"}, SampleRate: floatPtr(0.5)}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid route, got %v", err)
	}

	noPath := RouteConfig{Path: "  "}
	if err := noPath.Validate(); err == nil || !strings.Contains(err.Error(), "path is required") {
		t.Fatalf("expected path-required error, got %v", err)
	}

	badRate := RouteConfig{Path: "/", SampleRate: floatPtr(-0.01)}
	if err := badRate.Validate(); err == nil || !strings.Contains(err.Error(), "sample_rate for route") {
		t.Fatalf("expected sample_rate range error, got %v", err)
	}
}

func TestConfigValidate_WrapsDefaultsAndServiceErrors(t *testing.T) {
	// Defaults error wrapped with "defaults:"
	c1 := Config{Defaults: Defaults{SampleRate: -0.1}}
	if err := c1.Validate(); err == nil || !strings.Contains(err.Error(), "defaults:") {
		t.Fatalf("expected defaults wrapper error, got %v", err)
	}

	// Service error is wrapped with "service \"<name>\""
	c2 := Config{
		Defaults: Defaults{SampleRate: 0.1},
		Services: []ServiceConfig{{Name: "", Routes: nil}},
	}
	if err := c2.Validate(); err == nil || !strings.Contains(err.Error(), "service \"index 0\"") {
		t.Fatalf("expected service wrapper error, got %v", err)
	}
}

func TestLoad_UsesDefaultConfigPath(t *testing.T) {
	// Create a config file at the default relative path used when Load("")
	// is called, so we don't depend on the repository layout or current
	// working directory.
	if err := os.MkdirAll("configuration", 0o755); err != nil {
		t.Fatalf("failed to create configuration dir: %v", err)
	}
	path := filepath.Join("configuration", "log-sampling.yml")
	content := []byte("defaults:\n  enabled: true\n  sample_rate: 0.1\n")
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("failed to write default config file: %v", err)
	}
	defer func() {
		_ = os.Remove(path)
		_ = os.Remove("configuration")
	}()

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load(\"\") returned error: %v", err)
	}

	if !cfg.Defaults.Enabled || cfg.Defaults.SampleRate != 0.1 {
		t.Fatalf("unexpected defaults: %+v", cfg.Defaults)
	}
}

func TestLoad_InvalidPath(t *testing.T) {
	if _, err := Load("non-existent-file.yml"); err == nil || !strings.Contains(err.Error(), "read log-sampling config") {
		t.Fatalf("expected read error for invalid path, got %v", err)
	}
}

func TestLoad_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.yml")
	if err := os.WriteFile(path, []byte("   \n"), 0o644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "is empty") {
		t.Fatalf("expected empty-file error, got %v", err)
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yml")
	if err := os.WriteFile(path, []byte("defaults: [not, valid"), 0o644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "parse log-sampling config") {
		t.Fatalf("expected parse error, got %v", err)
	}
}

func TestLoad_InvalidSemanticConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad-semantic.yml")
	content := []byte("defaults:\n  enabled: true\n  sample_rate: 1.5\n")
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "validate log-sampling config") {
		t.Fatalf("expected validation error, got %v", err)
	}
}
