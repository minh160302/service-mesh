package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"sidecar/internal/tracing"
)

var (
	transportMaxIdleConns        = 64 // maximum number of reusable HTTP connections, adjustable as needed
	transportIdleConnTimeout     = 60 * time.Second
	transportTLSHandshakeTimeout = 10 * time.Second
)

func NewReverseProxy(targetURL string, tracer tracing.Tracer) (*httputil.ReverseProxy, error) {
	u, err := url.Parse(targetURL)
	if err != nil {
		return nil, err
	}

	proxy := httputil.NewSingleHostReverseProxy(u)
	originalDirector := proxy.Director

	proxy.Director = func(r *http.Request) {
		originalDirector(r)
		tracer.InjectTrace(r.Context(), r)
	}

	proxy.Transport = &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        transportMaxIdleConns,
		IdleConnTimeout:     transportIdleConnTimeout,
		TLSHandshakeTimeout: transportTLSHandshakeTimeout,
	}

	return proxy, nil
}
