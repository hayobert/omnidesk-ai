package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestObservabilityMetricsUseSharedRegistry(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewObservabilityHandler()
	r := gin.New()
	r.Use(h.Middleware())
	r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/metrics", h.MetricsHandler(""))

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("ping status %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := rec.Body.String()
	if !strings.Contains(body, `omnidesk_http_requests_total{method="GET",route="/ping",status="200"} 1`) {
		t.Fatalf("missing HTTP metric sample:\n%s", body)
	}
}
