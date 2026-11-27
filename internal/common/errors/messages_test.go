package errors

import (
	"encoding/json"
	stderrors "errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMessageForAllCodes(t *testing.T) {
	codes := []string{
		CodeOK, CodeInvalidRequest, CodeValidation, CodeNotFound, CodeForbidden,
		CodeUnauthorized, CodeConflict, CodeInternal, CodeDatabase, CodeRateLimited,
		CodeTenantMissing, CodeInvalidTenant, CodeNotReady, CodeInvalidCredentials,
		CodeInvalidRefresh, CodeRefreshReuse, CodeMemberNotFound, CodeModelConfigMissing,
		CodeAIRetryExhausted, CodeKnowledgeNotFound, CodeDocumentNotFound, CodeBillingPlanMissing,
		// 未登记的业务码：从受控 code 生成可读短语。
		CodeInvalidPage, CodeInvalidPageSize, CodeInvalidLimit, CodeInvalidCursor,
		CodeTicketNotFound, CodeWorkflowRunNotFound, CodeExportFailed,
		"INVALID_PERMISSION_CODES",
		// code_business.go 中的全部码（含新追加的码）也必须有安全文案。
		CodeAccountInactive, CodeApiKeyScopeDenied, CodeWebhookProcessingFailed,
		CodeVisitorConversationMismatch, CodeWorkflowNameExists,
	}
	for _, code := range codes {
		msg := MessageFor(code)
		if msg == "" {
			t.Fatalf("empty message for code %q", code)
		}
		lower := strings.ToLower(msg)
		for _, forbidden := range []string{"select ", "insert ", "update ", "delete ", "stack", "trace", "secret", "password=", "sql"} {
			if strings.Contains(lower, forbidden) {
				t.Fatalf("unsafe message %q for code %q contains %q", msg, code, forbidden)
			}
		}
	}

	cases := []struct {
		code string
		want string
	}{
		{code: CodeInvalidPage, want: "invalid page"},
		{code: CodeInvalidPageSize, want: "invalid page size"},
		{code: CodeInvalidLimit, want: "invalid limit"},
		{code: CodeInvalidCursor, want: "invalid cursor"},
		{code: CodeTicketNotFound, want: "ticket not found"},
		{code: CodeInvalidIdentity, want: "user identity is invalid"},
	}
	for _, tc := range cases {
		if got := MessageFor(tc.code); got != tc.want {
			t.Fatalf("MessageFor(%q)=%q, want %q", tc.code, got, tc.want)
		}
	}

	// 不可信 code（含换行、SQL、密钥片段）必须回退到通用文案。
	unsafe := "INVALID\nSELECT * FROM users WHERE secret='abc'"
	if got := MessageFor(unsafe); got != defaultMessages[CodeInternal] {
		t.Fatalf("unsafe code produced %q", got)
	}
}

func TestAbortWithErrorNeverLeaksInternalDetail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "wrap with internal message and cause",
			err: Wrap(CodeInvalidRequest, "sql: SELECT * FROM users secret=topsecret", http.StatusBadRequest,
				stderrors.New("stack trace at /internal/path")),
			want: MessageFor(CodeInvalidRequest),
		},
		{
			name: "plain error with internal message",
			err:  New(CodeDatabase, "pq: password=abc connection refused", http.StatusInternalServerError),
			want: MessageFor(CodeDatabase),
		},
		{
			name: "explicit public override",
			err:  NewPublic(CodeInvalidRequest, "request body is invalid", http.StatusBadRequest),
			want: "request body is invalid",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.GET("/", func(c *gin.Context) { AbortWithError(c, tc.err) })
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
			var body struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Message != tc.want {
				t.Fatalf("message=%q want %q", body.Message, tc.want)
			}
			for _, forbidden := range []string{"SELECT", "secret", "topsecret", "stack", "password=", "trace"} {
				if strings.Contains(body.Message, forbidden) {
					t.Fatalf("message leaked %q: %q", forbidden, body.Message)
				}
			}
		})
	}
}
