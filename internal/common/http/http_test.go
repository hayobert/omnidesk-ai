package http

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestEnvelopeContainsStandardFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("request_id", "trace-test"); c.Next() })
	r.GET("/ok", func(c *gin.Context) { OK(c, 200, gin.H{"id": "x"}) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/ok", nil))
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"code", "message", "data", "traceId"} {
		if _, ok := got[key]; !ok {
			t.Fatalf("missing envelope field %q", key)
		}
	}
	if got["traceId"] != "trace-test" {
		t.Fatalf("unexpected traceId: %v", got["traceId"])
	}
}
