package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.opentelemetry.io/otel/propagation"

	"sidecar/internal/config"
	"sidecar/internal/health"
	"sidecar/internal/logs"
	"sidecar/internal/metrics"
	"sidecar/internal/proxy"
	"sidecar/internal/tracing"
)

const (
	httpClientTimeout = 30 * time.Second
)

func main() {
	_ = godotenv.Load()
	cfg := config.FromEnv()
	port := config.Getenv("PORT", "8888")
	upstreamURL := config.Getenv("UPSTREAM_URL", "")

	if err := cfg.Validate(); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	logStartup(cfg, port)

	controllerURL := config.Getenv("CONTROLLER_URL", "")

	exporter := logs.NewAlloyExporter(cfg)

	tracer := tracing.Tracer{
		Propagator: propagation.TraceContext{},
	}

	var sampler *logs.Sampler
	if controllerURL == "" {
		log.Printf("Log sampling disabled: CONTROLLER_URL not set")
	} else {
		if s, err := logs.NewSamplerFromController(controllerURL, cfg.ServiceName); err != nil {
			log.Printf("Log sampling disabled: failed to load config from controller at %s: %v", controllerURL, err)
		} else {
			sampler = s
			log.Printf("Log sampling enabled via controller at %s for service %s", controllerURL, cfg.ServiceName)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	hc := startHealthChecker(ctx, cfg, upstreamURL)
	r := buildRouter(cfg, exporter, tracer, hc, upstreamURL, ctx, sampler)

	if cfg.OutboundPort != "" {
		go startOutboundInterceptor(cfg.OutboundPort, tracer)
	}

	startServer(r, port)
}

func buildRouter(
	cfg config.Config,
	exporter logs.LogExporter,
	tracer tracing.Tracer,
	hc *health.Checker,
	upstreamURL string,
	sidecarCtx context.Context,
	sampler *logs.Sampler,
) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	registerMiddlewares(r, cfg, exporter, tracer, sidecarCtx, sampler)
	registerCoreRoutes(r, cfg, hc)
	registerProxyRoutes(r, upstreamURL, tracer)

	log.Printf("DEBUG: Setting up Tempo tracing with URL: %s", cfg.TempoURL)

	if err := tracing.SetupTempoTracing(cfg.TempoURL, cfg.ServiceName, cfg.ServiceVersion, cfg.Namespace, cfg.PodName, sidecarCtx); err != nil {
		log.Printf("ERROR: Failed to setup tracing: %v", err)
	} else {
		log.Printf("DEBUG: Tempo tracing setup successful")
	}

	return r
}

func registerCoreRoutes(r *gin.Engine, cfg config.Config, hc *health.Checker) {
	r.GET("/health", createHealthHandler(cfg))
	r.GET("/healthz", wrapHealthCheck(hc.LivenessHandler))
	r.GET("/readyz", wrapHealthCheck(hc.ReadinessHandler))
	r.GET("/metrics", metrics.Handler())
}

func createHealthHandler(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"service":   cfg.ServiceName,
			"version":   cfg.ServiceVersion,
			"namespace": cfg.Namespace,
			"pod":       cfg.PodName,
			"time":      time.Now().UTC().Format(time.RFC3339),
		})
	}
}

func wrapHealthCheck(hf func(http.ResponseWriter, *http.Request)) gin.HandlerFunc {
	return func(c *gin.Context) {
		hf(c.Writer, c.Request)
	}
}

func registerMiddlewares(r *gin.Engine, cfg config.Config, exporter logs.LogExporter, tracer tracing.Tracer, sidecarCtx context.Context, sampler *logs.Sampler) {
	r.Use(metrics.OTelMetricsMiddleware(cfg.ServiceName, cfg.PodName, cfg.Namespace))
	r.Use(logs.LoggingMiddleware(cfg, exporter, tracer, sidecarCtx, sampler))
	log.Printf("Middlewares registered: Metrics + Logging")
}

func registerProxyRoutes(r *gin.Engine, upstreamURL string, tracer tracing.Tracer) {
	if upstreamURL == "" {
		log.Printf("Proxy disabled: UPSTREAM_URL not set")
		return
	}

	rp, err := proxy.NewReverseProxy(upstreamURL, tracer)
	if err != nil {
		log.Printf("Proxy disabled: failed to init reverse proxy: %v", err)
		return
	}

	r.Any("/api/*path", func(c *gin.Context) {
		originalPath := c.Request.URL.Path
		path := c.Param("path")

		c.Set("real_path", path)

		c.Request.URL.Path = path

		log.Printf("Proxying: %s -> %s%s", originalPath, upstreamURL, path)
		rp.ServeHTTP(c.Writer, c.Request)
	})

	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/health" || path == "/healthz" || path == "/readyz" || path == "/metrics" {
			c.Next()
			return
		}

		c.Set("real_path", path)
		log.Printf("Proxying: %s -> %s%s", path, upstreamURL, path)
		rp.ServeHTTP(c.Writer, c.Request)
	})

	log.Printf("Proxy enabled: all routes -> %s", upstreamURL)
}

func startHealthChecker(
	ctx context.Context,
	cfg config.Config,
	upstreamURL string,
) *health.Checker {
	hc := health.NewChecker()
	hc.Start(ctx, cfg.AlloyOTLPURL, upstreamURL)
	return hc
}

func startServer(r *gin.Engine, port string) {
	logEndpoints(port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func logStartup(cfg config.Config, port string) {
	log.Printf("Starting %s %s (namespace=%s pod=%s) on :%s",
		cfg.ServiceName, cfg.ServiceVersion, cfg.Namespace, cfg.PodName, port)
}

func logEndpoints(port string) {
	log.Printf("Endpoints:")
	log.Printf("  Health:    http://0.0.0.0:%s/health", port)
	log.Printf("  Liveness:  http://0.0.0.0:%s/healthz", port)
	log.Printf("  Readiness: http://0.0.0.0:%s/readyz", port)
	log.Printf("  Metrics:   http://0.0.0.0:%s/metrics", port)
	log.Printf("  Proxy:     http://0.0.0.0:%s/api/* (if UPSTREAM_URL set)", port)
}

func startOutboundInterceptor(port string, tracer tracing.Tracer) {
	log.Printf("Starting outbound traffic interceptor on port %s", port)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handleOutboundRequest(w, r, tracer)
	})

	server := &http.Server{
		Addr:    ":" + port,
		Handler: handler,
	}

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Outbound interceptor error: %v", err)
	}
}

func handleOutboundRequest(w http.ResponseWriter, r *http.Request, tracer tracing.Tracer) {
	targetURL := buildTargetURL(r)
	log.Printf("Intercepted outbound request to: %s", targetURL)

	ctx := tracer.ExtractOrGenerateTrace(r.Context(), r)

	resp, err := executeOutboundRequest(ctx, r, targetURL, tracer)
	if err != nil {
		log.Printf("ERROR: Outbound request failed: %v", err)
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	copyResponseToWriter(w, resp)
}

func buildTargetURL(r *http.Request) string {
	targetHost := r.Host
	if targetHost == "" {
		targetHost = r.Header.Get("X-Forwarded-Host")
	}
	if targetHost != "" && strings.Contains(targetHost, ":8080") {
		targetHost = strings.Replace(targetHost, ":8080", ":8888", 1)
	}

	targetURL := "http://" + targetHost + r.URL.Path
	if r.URL.RawQuery != "" {
		targetURL += "?" + r.URL.RawQuery
	}
	return targetURL
}

func executeOutboundRequest(ctx context.Context, r *http.Request, targetURL string, tracer tracing.Tracer) (*http.Response, error) {
	proxyReq, err := http.NewRequestWithContext(ctx, r.Method, targetURL, r.Body)
	if err != nil {
		return nil, err
	}

	for k, vv := range r.Header {
		for _, v := range vv {
			proxyReq.Header.Add(k, v)
		}
	}

	tracer.InjectTrace(ctx, proxyReq)

	client := &http.Client{
		Timeout: httpClientTimeout,
	}
	return client.Do(proxyReq)
}

func copyResponseToWriter(w http.ResponseWriter, resp *http.Response) {
	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)

	if _, copyErr := io.Copy(w, resp.Body); copyErr != nil {
		log.Printf("ERROR: Failed to copy response body: %v", copyErr)
	}
}
