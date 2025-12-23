package config

import (
	"fmt"
	"os"
)

// Config holds identity and environment metadata used for resource labeling
// and connecting to the OTLP endpoint (Alloy).
type Config struct {
	ServiceName    string
	ServiceVersion string
	PodName        string
	Namespace      string
	AlloyOTLPURL   string
	TempoURL       string
	OutboundPort   string
}

// FromEnv builds a Config using environment variables with sensible defaults.
func FromEnv() Config {
	return Config{
		ServiceName:    Getenv("SERVICE_NAME", "meshctl"),
		ServiceVersion: Getenv("SERVICE_VERSION", "v1"),
		PodName:        Getenv("POD_NAME", "unknown"),
		Namespace:      Getenv("POD_NAMESPACE", "default"),
		AlloyOTLPURL:   Getenv("ALLOY_OTLP_URL", "http://alloy:4318/v1/logs"),
		TempoURL:       Getenv("TEMPO_URL", "http://tempo:4318"),
		OutboundPort:   Getenv("OUTBOUND_PORT", ""),
	}
}

// Getenv returns the value of k from environment, or def if unset/empty.
// Exported so other packages (e.g., main) can reuse it for non-config knobs.
func Getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// Validate ensures required config values are present.
func (c Config) Validate() error {
	if c.AlloyOTLPURL == "" {
		return fmt.Errorf("missing Alloy OTLP URL")
	}
	if c.ServiceName == "" {
		return fmt.Errorf("missing ServiceName")
	}
	return nil
}
