package logs

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/propagation"

	"sidecar/internal/config"
	"sidecar/internal/models"
	"sidecar/internal/tracing"
)

var sidecarCtx = context.Background()

type mockExporter struct {
	got []models.OTelLogRecord
}

func (m *mockExporter) Export(_ context.Context, rec models.OTelLogRecord) error {
	m.got = append(m.got, rec)
	return nil
}

func TestMiddleware_ExportsRecord_UsesFullPathAndSize(t *testing.T) {
	gin.SetMode(gin.TestMode)
	exp := &mockExporter{}
	tracer := tracing.Tracer{
		Propagator: propagation.TraceContext{},
	}
	cfg := config.Config{ServiceName: "svc", ServiceVersion: "v1", PodName: "pod", Namespace: "ns", AlloyOTLPURL: "http://x"}

	r := gin.New()
	r.Use(LoggingMiddleware(cfg, exp, tracer, sidecarCtx, nil))
	r.GET("/hello/:name", func(c *gin.Context) {
		time.Sleep(2 * time.Millisecond) // ensure nonzero latency
		c.String(http.StatusOK, "hi")
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/hello/alice", nil)
	r.ServeHTTP(w, req)

	// Give the async goroutine a tiny moment.
	time.Sleep(10 * time.Millisecond)

	if len(exp.got) == 0 {
		t.Fatalf("expected export to be called")
	}
	rec := exp.got[0]
	if rec.Path != "/hello/alice" || rec.Method != "GET" || rec.Status != 200 {
		t.Fatalf("unexpected record: %+v", rec)
	}
	if rec.ResponseBytes == 0 {
		t.Fatalf("expected nonzero response bytes")
	}
}

func TestClientIP_Paths(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest("GET", "/x", nil)

	// Case 1: XFF present
	req.Header.Set("X-Forwarded-For", "2.2.2.2, 3.3.3.3")
	c.Request = req
	if ip := clientIP(c); ip != "2.2.2.2" {
		t.Fatalf("expected 2.2.2.2, got %s", ip)
	}

	// Case 2: RemoteAddr host:port
	req2 := httptest.NewRequest("GET", "/x", nil)
	req2.RemoteAddr = net.JoinHostPort("4.4.4.4", "8080")
	c.Request = req2
	if ip := clientIP(c); ip != "4.4.4.4" {
		t.Fatalf("expected 4.4.4.4, got %s", ip)
	}
}
