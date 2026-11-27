package http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
)

func testContext(query string) *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/?"+query, nil)
	return c
}

func TestParseIntQuery(t *testing.T) {
	cases := []struct {
		name     string
		query    string
		fallback int
		min      int
		max      int
		code     string
		want     int
		wantErr  bool
	}{
		{name: "valid", query: "limit=20", fallback: 50, min: 1, max: 100, code: apperrors.CodeInvalidLimit, want: 20},
		{name: "missing uses fallback", query: "", fallback: 50, min: 1, max: 100, code: apperrors.CodeInvalidLimit, want: 50},
		{name: "blank uses fallback", query: "limit=%20", fallback: 50, min: 1, max: 100, code: apperrors.CodeInvalidLimit, want: 50},
		{name: "not a number", query: "limit=abc", fallback: 50, min: 1, max: 100, code: apperrors.CodeInvalidLimit, wantErr: true},
		{name: "below min", query: "limit=0", fallback: 50, min: 1, max: 100, code: apperrors.CodeInvalidLimit, wantErr: true},
		{name: "above max", query: "limit=101", fallback: 50, min: 1, max: 100, code: apperrors.CodeInvalidLimit, wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, appErr := ParseIntQuery(testContext(tc.query), "limit", tc.fallback, tc.min, tc.max, tc.code)
			if tc.wantErr {
				if appErr == nil {
					t.Fatalf("expected AppError, got value %d", got)
				}
				if appErr.Code != tc.code || appErr.Status != http.StatusBadRequest {
					t.Fatalf("code=%q status=%d, want %q/%d", appErr.Code, appErr.Status, tc.code, http.StatusBadRequest)
				}
				if appErr.Message != apperrors.MessageFor(tc.code) {
					t.Fatalf("message=%q want safe default %q", appErr.Message, apperrors.MessageFor(tc.code))
				}
				return
			}
			if appErr != nil {
				t.Fatalf("unexpected error: %v", appErr)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestParsePageLimit(t *testing.T) {
	cases := []struct {
		name        string
		query       string
		maxPage     int
		wantPage    int
		wantSize    int
		wantErrCode string
	}{
		{name: "defaults", query: "", maxPage: 100, wantPage: 1, wantSize: 20},
		{name: "explicit page and canonical size", query: "page=3&page_size=10", maxPage: 100, wantPage: 3, wantSize: 10},
		{name: "legacy size alias", query: "page=2&pageSize=30", maxPage: 100, wantPage: 2, wantSize: 30},
		{name: "canonical alias wins", query: "page_size=50&pageSize=30", maxPage: 100, wantPage: 1, wantSize: 50},
		{name: "page above max", query: "page=101", maxPage: 100, wantErrCode: apperrors.CodeInvalidPage},
		{name: "invalid page", query: "page=abc", maxPage: 100, wantErrCode: apperrors.CodeInvalidPage},
		{name: "invalid size", query: "page_size=0", maxPage: 100, wantErrCode: apperrors.CodeInvalidPageSize},
		{name: "size above max", query: "pageSize=101", maxPage: 100, wantErrCode: apperrors.CodeInvalidPageSize},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page, size, appErr := ParsePageLimit(testContext(tc.query), tc.maxPage)
			if tc.wantErrCode != "" {
				if appErr == nil || appErr.Code != tc.wantErrCode {
					t.Fatalf("code=%v want %q", appErr, tc.wantErrCode)
				}
				if appErr.Status != http.StatusBadRequest {
					t.Fatalf("status=%d want 400", appErr.Status)
				}
				return
			}
			if appErr != nil {
				t.Fatalf("unexpected error: %v", appErr)
			}
			if page != tc.wantPage || size != tc.wantSize {
				t.Fatalf("page=%d size=%d, want %d/%d", page, size, tc.wantPage, tc.wantSize)
			}
		})
	}
}

func TestParseInt64Query(t *testing.T) {
	cases := []struct {
		name    string
		query   string
		want    int64
		wantErr bool
	}{
		{name: "valid", query: "afterSequence=123456789", want: 123456789},
		{name: "missing", query: "", want: 0},
		{name: "negative", query: "afterSequence=-1", wantErr: true},
		{name: "not a number", query: "afterSequence=abc", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, appErr := ParseInt64Query(testContext(tc.query), "afterSequence", 0, 0, 1<<62, apperrors.CodeInvalidCursor)
			if tc.wantErr {
				if appErr == nil || appErr.Code != apperrors.CodeInvalidCursor {
					t.Fatalf("expected INVALID_CURSOR error, got %v", appErr)
				}
				return
			}
			if appErr != nil {
				t.Fatalf("unexpected error: %v", appErr)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}
