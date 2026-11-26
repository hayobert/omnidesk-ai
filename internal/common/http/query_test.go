package http

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestQueryIntAliases(t *testing.T) {
	gin.SetMode(gin.TestMode)
	keys := []string{"page_size", "pageSize"}

	cases := []struct {
		name    string
		query   string
		want    int
		wantErr bool
	}{
		{name: "canonical", query: "page_size=50", want: 50},
		{name: "legacy alias", query: "pageSize=30", want: 30},
		{name: "canonical wins", query: "page_size=50&pageSize=30", want: 50},
		{name: "absent", query: "", want: 20},
		{name: "invalid canonical", query: "page_size=0", wantErr: true},
		{name: "invalid alias", query: "pageSize=101", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("GET", "/?"+tc.query, nil)
			got, err := QueryIntAliases(c, keys, 20, 1, 100)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got value %d", got)
				}
				if err.Error() != "page_size is outside the allowed range" {
					t.Fatalf("unexpected error message: %q", err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestQueryAlias(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/?sortBy=priority", nil)
	if got := QueryAlias(c, "sort_by", "sortBy"); got != "priority" {
		t.Fatalf("got %q, want priority", got)
	}

	c, _ = gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/?sort_by=created_at", nil)
	if got := QueryAlias(c, "sort_by", "sortBy"); got != "created_at" {
		t.Fatalf("got %q, want created_at", got)
	}
}
