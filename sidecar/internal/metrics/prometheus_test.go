package metrics

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestOTelMetricsMiddleware_200and500Paths(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(OTelMetricsMiddleware("svc", "pod", "ns"))
	r.GET("/ok", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.GET("/err", func(c *gin.Context) { c.String(http.StatusInternalServerError, "bad") })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/ok", nil))
	r.ServeHTTP(w, httptest.NewRequest("GET", "/err", nil))

	// Not asserting metric values to avoid adding extra dependencies;
	// the goal is to execute both branches (200 and 500+).
}

func TestObserveRequest_SizeBranches(t *testing.T) {
	ObserveRequest("svc", "pod", "ns", "GET", "/x", 200, 0.123, 0, 0)         // no sizes recorded
	ObserveRequest("svc", "pod", "ns", "GET", "/x", 200, 0.123, 100, 200)     // sizes recorded
	// Just ensure no panic; histograms accept observations.
	time.Sleep(1 * time.Millisecond)
}

func TestHandler_ExposesMetrics(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/metrics", Handler())

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/metrics", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 from /metrics, got %d", w.Code)
	}
	if len(w.Body.Bytes()) == 0 {
		t.Fatalf("expected non-empty metrics response")
	}
}
