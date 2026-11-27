package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func newTestContext() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	return c, rec
}

func TestBufferedResponseWriterReleasesResponse(t *testing.T) {
	c, rec := newTestContext()
	w := newBufferedResponseWriter(c.Writer)
	c.Writer = w

	c.JSON(http.StatusCreated, gin.H{"ok": true})
	if rec.Body.Len() != 0 {
		t.Fatalf("response was flushed before release: %q", rec.Body.String())
	}

	w.release()
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("body = %q, want JSON body", rec.Body.String())
	}
}

func TestBufferedResponseWriterCanReplaceAfterReset(t *testing.T) {
	c, rec := newTestContext()
	w := newBufferedResponseWriter(c.Writer)
	c.Writer = w

	c.JSON(http.StatusOK, gin.H{"committed": true})
	w.reset()
	c.JSON(http.StatusInternalServerError, gin.H{"error": "commit failed"})
	w.release()

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if strings.Contains(rec.Body.String(), "committed") {
		t.Fatalf("original body leaked into response: %q", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "commit failed") {
		t.Fatalf("body = %q, want replacement error", rec.Body.String())
	}
}

func TestBufferedResponseWriterStreamsLargeBody(t *testing.T) {
	c, rec := newTestContext()
	w := newBufferedResponseWriter(c.Writer)
	c.Writer = w

	body := strings.Repeat("x", responseBufferLimit+1)
	c.String(http.StatusOK, "%s", body)
	if !w.stream {
		t.Fatal("writer did not switch to pass-through for a large body")
	}
	w.release()

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.Len() != len(body) {
		t.Fatalf("body length = %d, want %d", rec.Body.Len(), len(body))
	}
}

func TestBufferedResponseWriterStatusAndWritten(t *testing.T) {
	c, _ := newTestContext()
	w := newBufferedResponseWriter(c.Writer)

	if w.Written() {
		t.Fatal("fresh writer reports Written")
	}
	w.WriteHeader(http.StatusNoContent)
	if got := w.Status(); got != http.StatusNoContent {
		t.Fatalf("Status() = %d, want %d", got, http.StatusNoContent)
	}
	if !w.Written() {
		t.Fatal("writer does not report Written after WriteHeader")
	}
}
