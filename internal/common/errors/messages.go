package errors

import "strings"

// 默认对外错误提示。key 为错误码，value 为安全的用户可读文案。
// 业务可通过 PublicMessage 覆盖默认值；内部 Message/Cause 禁止直接返回。
var defaultMessages = map[string]string{
	CodeOK:                 "success",
	CodeInvalidRequest:     "invalid request",
	CodeValidation:         "validation failed",
	CodeNotFound:           "resource not found",
	CodeForbidden:          "permission denied",
	CodeUnauthorized:       "authentication required",
	CodeConflict:           "resource conflict",
	CodeInternal:           "an internal error occurred",
	CodeDatabase:           "database operation failed",
	CodeRateLimited:        "too many requests; please try again later",
	CodeTenantMissing:      "tenant transaction is unavailable",
	CodeInvalidTenant:      "tenant identity is invalid",
	CodeNotReady:           "service is not ready",
	CodeInvalidCredentials: "invalid credentials",
	CodeInvalidRefresh:     "invalid refresh token",
	CodeRefreshReuse:       "refresh token reuse detected",
	CodeMemberNotFound:     "member not found",
	CodeModelConfigMissing: "model configuration is missing",
	CodeAIRetryExhausted:   "AI request retries exhausted",
	CodeKnowledgeNotFound:  "knowledge base not found",
	CodeDocumentNotFound:   "document not found",
	CodeBillingPlanMissing: "default billing plan is unavailable",
	CodeInvalidIdentity:    "user identity is invalid",
	CodeInvalidUserContext: "invalid user context",
}

// MessageFor 返回错误码对应的安全默认提示。
// 未在 defaultMessages 中登记的业务码，会从受控的错误码字符生成可读英文短语；
// 非法/不可信的 code 一律回退到通用内部错误文案，绝不携带内部错误、SQL、堆栈或密钥。
func MessageFor(code string) string {
	if msg, ok := defaultMessages[code]; ok {
		return msg
	}
	if !isPublicCode(code) {
		return defaultMessages[CodeInternal]
	}
	parts := strings.Split(code, "_")
	words := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			words = append(words, strings.ToLower(part))
		}
	}
	if len(words) == 0 {
		return defaultMessages[CodeInternal]
	}
	return strings.Join(words, " ")
}

// isPublicCode 只允许由大写字母、数字和下划线组成的受控错误码参与文案生成。
func isPublicCode(code string) bool {
	if code == "" || len(code) > 128 {
		return false
	}
	for _, r := range code {
		if (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '_' {
			return false
		}
	}
	return true
}
