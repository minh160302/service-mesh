package config

import (
	"os"
	"testing"
)

func TestGetenv_DefaultAndValue(t *testing.T) {
	t.Setenv("FOO", "bar")
	if got := Getenv("FOO", "zzz"); got != "bar" {
		t.Fatalf("want bar, got %q", got)
	}
	if got := Getenv("MISSING", "def"); got != "def" {
		t.Fatalf("want def, got %q", got)
	}
}

func TestFromEnv_AndValidate(t *testing.T) {
	t.Setenv("SERVICE_NAME", "svc")
	t.Setenv("SERVICE_VERSION", "v9")
	t.Setenv("POD_NAME", "pod-1")
	t.Setenv("POD_NAMESPACE", "ns-1")
	t.Setenv("ALLOY_OTLP_URL", "http://127.0.0.1:4318/v1/logs")

	cfg := FromEnv()
	if cfg.ServiceName != "svc" || cfg.ServiceVersion != "v9" || cfg.PodName != "pod-1" || cfg.Namespace != "ns-1" {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("validate failed: %v", err)
	}
}

func TestValidate_MissingFields(t *testing.T) {
	// Empty URL
	c1 := Config{ServiceName: "svc", AlloyOTLPURL: ""}
	if err := c1.Validate(); err == nil {
		t.Fatal("expected error for missing URL")
	}
	// Empty service name
	c2 := Config{ServiceName: "", AlloyOTLPURL: "http://x"}
	if err := c2.Validate(); err == nil {
		t.Fatal("expected error for missing ServiceName")
	}
	_ = os.Unsetenv
}
