package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
)

func TestRequestContextInjectsHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestContext())
	r.GET("/", func(c *gin.Context) {
		cases := map[string]string{
			tenant.ContextHeaderAuthorization:     "Bearer token",
			tenant.ContextHeaderUserAgent:         "test-agent",
			tenant.ContextHeaderXRealIP:           "203.0.113.9",
			tenant.ContextHeaderXForwardedProto:   "https",
			tenant.ContextHeaderIdempotencyKey:    "idem-1",
			tenant.ContextHeaderXPlatformAdminKey: "admin-key",
			tenant.ContextHeaderXHubSignature256:  "sha256=sig",
		}
		for key, want := range cases {
			if got := commonhttp.Header(c, key); got != want {
				t.Errorf("Header(%s)=%q want=%q", key, got, want)
			}
		}
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer token")
	req.Header.Set("User-Agent", "test-agent")
	req.Header.Set("X-Real-IP", "203.0.113.9")
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("Idempotency-Key", "idem-1")
	req.Header.Set("X-Platform-Admin-Key", "admin-key")
	req.Header.Set("X-Hub-Signature-256", "sha256=sig")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("status=%d want=%d", w.Code, http.StatusNoContent)
	}
}
