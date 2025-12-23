package health

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLivenessReadinessHandlers(t *testing.T) {
	c := NewChecker()
	// liveness
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/healthz", nil)
	c.LivenessHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("liveness expected 200, got %d", w.Code)
	}
	// readiness (initial false)
	w2 := httptest.NewRecorder()
	c.ReadinessHandler(w2, req)
	if w2.Code != http.StatusServiceUnavailable {
		t.Fatalf("readiness expected 503 initially, got %d", w2.Code)
	}
}

func TestCheckAll_PositiveAndNegative(t *testing.T) {
	// Fake Alloy TCP endpoint
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	alloyURL := "http://" + ln.Addr().String()

	// Upstream HTTP HEAD 200
	upOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer upOK.Close()

	c := NewChecker()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Directly exercise success branch
	if ok := c.checkAll(ctx, alloyURL, upOK.URL); !ok {
		t.Fatalf("expected checkAll to succeed")
	}
	c.ready.Store(true)
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/readyz", nil)
	c.ReadinessHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("readiness expected 200 after success, got %d", w.Code)
	}

	// Upstream returns 502 -> should fail branch
	upBad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad", http.StatusBadGateway)
	}))
	defer upBad.Close()
	if ok := c.checkAll(ctx, alloyURL, upBad.URL); ok {
		t.Fatalf("expected checkAll to fail with 502 upstream")
	}
}
