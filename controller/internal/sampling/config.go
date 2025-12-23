package sampling

import (
	"fmt"
	"os"
	"strings"

	"github.com/goccy/go-yaml"
)

const DefaultConfigPath = "configuration/log-sampling.yml"

type Config struct {
	Defaults Defaults        `yaml:"defaults" json:"defaults"`
	Services []ServiceConfig `yaml:"services" json:"services"`
}

type Defaults struct {
	// Enabled toggles sampling on/off globally. If false, callers are expected
	// to skip sampling and log all traffic.
	Enabled bool `yaml:"enabled" json:"enabled"`

	// SampleRate is a fraction in [0.0, 1.0] representing the proportion of
	// requests to log.
	SampleRate float64 `yaml:"sample_rate" json:"sample_rate"`
}

// ServiceConfig controls sampling for a specific upstream service.
type ServiceConfig struct {
	Name       string        `yaml:"name" json:"name"`
	SampleRate *float64      `yaml:"sample_rate,omitempty" json:"sample_rate,omitempty"`
	Routes     []RouteConfig `yaml:"routes,omitempty" json:"routes,omitempty"`
}

// RouteConfig controls sampling for a particular route within a service.
type RouteConfig struct {
	Path       string   `yaml:"path" json:"path"`
	Methods    []string `yaml:"methods,omitempty" json:"methods,omitempty"`
	SampleRate *float64 `yaml:"sample_rate,omitempty" json:"sample_rate,omitempty"`
}

// Load reads, parses, and validates a log-sampling configuration file.
//
// If path is empty, DefaultConfigPath is used.
func Load(path string) (*Config, error) {
	if path == "" {
		path = DefaultConfigPath
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read log-sampling config %q: %w", path, err)
	}

	if len(strings.TrimSpace(string(data))) == 0 {
		return nil, fmt.Errorf("log-sampling config %q is empty", path)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse log-sampling config %q: %w", path, err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate log-sampling config %q: %w", path, err)
	}

	return &cfg, nil
}

// Validate performs semantic validation of the configuration values.
func (c *Config) Validate() error {
	if err := c.Defaults.Validate(); err != nil {
		return fmt.Errorf("defaults: %w", err)
	}

	for i, svc := range c.Services {
		if err := svc.Validate(); err != nil {
			name := svc.Name
			if name == "" {
				name = fmt.Sprintf("index %d", i)
			}
			return fmt.Errorf("service %q: %w", name, err)
		}
	}

	return nil
}

// Validate checks the Defaults block.
func (d Defaults) Validate() error {
	if d.SampleRate < 0 || d.SampleRate > 1 {
		return fmt.Errorf("defaults.sample_rate must be between 0.0 and 1.0, got %v", d.SampleRate)
	}
	return nil
}

// Validate checks a ServiceConfig.
func (s ServiceConfig) Validate() error {
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("name is required")
	}

	if s.SampleRate != nil {
		if *s.SampleRate < 0 || *s.SampleRate > 1 {
			return fmt.Errorf("sample_rate must be between 0.0 and 1.0, got %v", *s.SampleRate)
		}
	}

	for i, r := range s.Routes {
		if err := r.Validate(); err != nil {
			return fmt.Errorf("route[%d]: %w", i, err)
		}
	}

	return nil
}

// Validate checks a RouteConfig.
func (r RouteConfig) Validate() error {
	if strings.TrimSpace(r.Path) == "" {
		return fmt.Errorf("path is required")
	}

	if r.SampleRate != nil {
		if *r.SampleRate < 0 || *r.SampleRate > 1 {
			return fmt.Errorf("sample_rate for route %q must be between 0.0 and 1.0, got %v", r.Path, *r.SampleRate)
		}
	}

	return nil
}
