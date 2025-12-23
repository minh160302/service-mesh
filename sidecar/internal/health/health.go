package health

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"sync/atomic"
	"time"
)

type Checker struct {
	ready atomic.Bool
}

var (
	healthTickerInterval = 5 * time.Second
	dialTimeout          = 1 * time.Second
	httpHeadTimeout      = 1 * time.Second
)

func NewChecker() *Checker {
	c := &Checker{}
	c.ready.Store(false)
	return c
}

func (c *Checker) LivenessHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func (c *Checker) ReadinessHandler(w http.ResponseWriter, r *http.Request) {
	if c.ready.Load() {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ready"))
		return
	}
	http.Error(w, "not ready", http.StatusServiceUnavailable)
}

// Start periodically tests critical dependencies without blocking requests.
// - alloyOTLPURL: e.g. http://alloy:4318 (we TCP-dial host:port)
// - upstreamURL: optional; if set, we HTTP-HEAD it
func (c *Checker) Start(ctx context.Context, alloyOTLPURL, upstreamURL string) {
	ticker := time.NewTicker(healthTickerInterval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				c.ready.Store(c.checkAll(ctx, alloyOTLPURL, upstreamURL))
			}
		}
	}()
}

func (c *Checker) checkAll(ctx context.Context, alloyURL, upstream string) bool {
	// Check Alloy reachability (TCP)
	if alloyURL != "" {
		if !tcpReachable(alloyURL, dialTimeout) {
			return false
		}
	}
	// Optional: upstream HEAD
	if upstream != "" {
		cl := http.Client{Timeout: httpHeadTimeout}
		req, _ := http.NewRequestWithContext(ctx, http.MethodHead, upstream, nil)
		resp, err := cl.Do(req)
		if err != nil || (resp.StatusCode >= http.StatusInternalServerError && resp.StatusCode != http.StatusNotImplemented) {
			return false
		}
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
	}
	return true
}

func tcpReachable(raw string, timeout time.Duration) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := u.Host
	if host == "" {
		host = raw
	}
	d := net.Dialer{Timeout: timeout}
	conn, err := d.Dial("tcp", host)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}
