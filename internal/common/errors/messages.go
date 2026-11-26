package errors

// 默认对外错误提示。key 为错误码，value 为安全的用户可读文案。
// 业务可通过 AppError.Message 覆盖默认值；禁止将内部错误细节直接返回。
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
}

// MessageFor 返回错误码对应的默认提示，未知错误码回退到内部错误提示。
func MessageFor(code string) string {
	if msg, ok := defaultMessages[code]; ok {
		return msg
	}
	return defaultMessages[CodeInternal]
}
