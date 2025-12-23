package metrics

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// Core metrics from requirements
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"service", "pod", "namespace", "method", "path", "status"},
	)

	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds",
			Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
		},
		[]string{"service", "pod", "namespace", "method", "path", "status"},
	)

	httpRequestSizeBytes = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_size_bytes",
			Help:    "Size of HTTP request bodies in bytes",
			Buckets: prometheus.ExponentialBuckets(100, 10, 8),
		},
		[]string{"service", "pod", "namespace", "method", "path"},
	)

	httpResponseSizeBytes = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_response_size_bytes",
			Help:    "Size of HTTP response bodies in bytes",
			Buckets: prometheus.ExponentialBuckets(100, 10, 8),
		},
		[]string{"service", "pod", "namespace", "method", "path", "status"},
	)

	httpErrorsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_errors_total",
			Help: "Total number of HTTP errors by status code family",
		},
		[]string{"service", "pod", "namespace", "status_family"},
	)

	requestTrafficTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "traffic_total",
			Help: "Total number of requests grouped by service and direction (inbound/outbound).",
		},
		[]string{"service", "pod", "namespace", "direction", "path"},
	)

	lastRequestTimestamp = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "last_request_timestamp_seconds",
			Help: "Unix timestamp of the last request received",
		},
		[]string{"service", "pod", "namespace"},
	)
)

const httpStatusServerErrorMin = 500

func init() {
	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(httpRequestDuration)
	prometheus.MustRegister(httpRequestSizeBytes)
	prometheus.MustRegister(httpResponseSizeBytes)
	prometheus.MustRegister(httpErrorsTotal)
	prometheus.MustRegister(requestTrafficTotal)
	prometheus.MustRegister(lastRequestTimestamp)
}

// Handler returns the Prometheus metrics handler
func Handler() gin.HandlerFunc {
	return gin.WrapH(promhttp.Handler())
}

// OTelMetricsMiddleware records standard HTTP request metrics (OTel format).
func OTelMetricsMiddleware(serviceName, podName, namespace string) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := time.Since(start).Seconds()
		status := strconv.Itoa(c.Writer.Status())
		method := c.Request.Method

		// Route template to reduce cardinality; fallback to raw path
		path := c.FullPath()
		if realPath, exists := c.Get("real_path"); exists {
			path = realPath.(string)
		} else if path == "" {
			path = c.Request.URL.Path
		}

		// Record core metrics with pod labels
		httpRequestsTotal.WithLabelValues(
			serviceName, podName, namespace, method, path, status,
		).Inc()

		httpRequestDuration.WithLabelValues(
			serviceName, podName, namespace, method, path, status,
		).Observe(duration)

		// Simple counter
		requestTrafficTotal.WithLabelValues(
			serviceName, podName, namespace, "inbound", path,
		).Inc()

		// Update timestamp
		lastRequestTimestamp.WithLabelValues(
			serviceName, podName, namespace,
		).SetToCurrentTime()

		// Track errors
		statusCode := c.Writer.Status()
		if statusCode >= 400 && statusCode < httpStatusServerErrorMin {
			httpErrorsTotal.WithLabelValues(
				serviceName, podName, namespace, "4xx",
			).Inc()
		} else if statusCode >= httpStatusServerErrorMin {
			httpErrorsTotal.WithLabelValues(
				serviceName, podName, namespace, "5xx",
			).Inc()
		}
	}
}

// ObserveRequest records detailed request metrics
func ObserveRequest(
	serviceName, podName, namespace, method, path string,
	status int,
	duration, reqSize, respSize float64,
) {
	statusStr := strconv.Itoa(status)

	if reqSize > 0 {
		httpRequestSizeBytes.WithLabelValues(
			serviceName, podName, namespace, method, path,
		).Observe(reqSize)
	}

	if respSize > 0 {
		httpResponseSizeBytes.WithLabelValues(
			serviceName, podName, namespace, method, path, statusStr,
		).Observe(respSize)
	}
}
