package logs

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"slices"
	"strings"
	"time"
)

// SamplingConfig mirrors the controller's sampling configuration JSON shape.
type SamplingConfig struct {
	Defaults SamplingDefaults  `json:"defaults"`
	Services []SamplingService `json:"services"`
}

type SamplingDefaults struct {
	Enabled    bool    `json:"enabled"`
	SampleRate float64 `json:"sample_rate"`
}

type SamplingService struct {
	Name       string          `json:"name"`
	SampleRate *float64        `json:"sample_rate,omitempty"`
	Routes     []SamplingRoute `json:"routes,omitempty"`
}

type SamplingRoute struct {
	Path       string   `json:"path"`
	Methods    []string `json:"methods,omitempty"`
	SampleRate *float64 `json:"sample_rate,omitempty"`
}

// Sampler decides whether a given request should be logged based on
// controller-provided configuration.
type Sampler struct {
	enabled     bool
	defaultRate float64
	rules       []routeRule
	randFn      func() float64
}

type routeRule struct {
	pattern string
	methods []string
	rate    float64
}

const samplingHTTPTimeout = 3 * time.Second

// NewSamplerFromController fetches sampling configuration from the controller
// at baseURL and builds a sampler for the given service.
func NewSamplerFromController(url, serviceName string) (*Sampler, error) {
	if url == "" {
		return nil, fmt.Errorf("controller URL is empty")
	}

	client := &http.Client{Timeout: samplingHTTPTimeout}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch sampling config: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("fetch sampling config: unexpected status %d", resp.StatusCode)
	}

	var cfg SamplingConfig
	if err := json.NewDecoder(resp.Body).Decode(&cfg); err != nil {
		return nil, fmt.Errorf("decode sampling config: %w", err)
	}

	return buildSampler(cfg, serviceName), nil
}

// buildSampler constructs a Sampler for a specific service from the full mesh-wide configuration.
func buildSampler(cfg SamplingConfig, serviceName string) *Sampler {
	// Locate the service-specific configuration if present.
	var svc *SamplingService
	for i := range cfg.Services {
		if cfg.Services[i].Name == serviceName {
			svc = &cfg.Services[i]
			break
		}
	}

	// Determine the effective default rate for this service.
	// Service-level sample_rate (if present) overrides global defaults.sample_rate.
	defaultRate := cfg.Defaults.SampleRate
	if svc != nil && svc.SampleRate != nil {
		defaultRate = *svc.SampleRate
	}

	s := &Sampler{
		enabled:     cfg.Defaults.Enabled,
		defaultRate: defaultRate,
		randFn:      rand.Float64,
	}

	// Build route-level rules for this service.
	if svc != nil {
		for _, r := range svc.Routes {
			if r.Path == "" {
				continue
			}
			effRate := s.defaultRate
			if r.SampleRate != nil {
				effRate = *r.SampleRate
			}
			s.rules = append(s.rules, routeRule{
				pattern: r.Path,
				methods: normalizeMethods(r.Methods),
				rate:    effRate,
			})
		}
	}

	return s
}

// ShouldLog returns true if this request should be logged.
func (logSampler *Sampler) ShouldLog(method, path string, status int) bool {
	if logSampler == nil {
		log.Printf("DEBUG: Sampler is nil")
		return false
	}
	if !logSampler.enabled {
		log.Printf("DEBUG: Sampler is disabled")
		return false
	}

	p := logSampler.defaultRate
	if len(logSampler.rules) > 0 {
		m := strings.ToUpper(method)
		for _, r := range logSampler.rules {
			if !matchPath(r.pattern, path) {
				continue
			}
			if len(r.methods) > 0 && !containsMethod(r.methods, m) {
				continue
			}
			p = r.rate
			break
		}
	}

	if p >= 1 {
		return true
	}
	if p <= 0 {
		return false
	}

	return logSampler.randFn() < p
}

func normalizeMethods(ms []string) []string {
	if len(ms) == 0 {
		return nil
	}
	out := make([]string, 0, len(ms))
	for _, m := range ms {
		m = strings.TrimSpace(m)
		if m == "" {
			continue
		}
		out = append(out, strings.ToUpper(m))
	}
	return out
}

// TODO: Update path matching logic
func matchPath(pattern, path string) bool {
	if pattern == "" {
		return false
	}

	var realPath = path

	if after, ok := strings.CutPrefix(path, "/api"); ok {
		realPath = after
	}

	if strings.HasSuffix(pattern, "/*") {
		prefix := strings.TrimSuffix(pattern, "/*")
		log.Printf("DEBUG: matchPath(%q, %q) -> %t", prefix, realPath, strings.HasPrefix(realPath, prefix))
		return strings.HasPrefix(realPath, prefix)
	}

	return realPath == pattern
}

func containsMethod(list []string, m string) bool {
	return slices.Contains(list, m)
}
