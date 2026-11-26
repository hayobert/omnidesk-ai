package errors

// 通用错误码。业务模块可在此按分组追加，保证全局唯一。
const (
	CodeOK             = "OK"
	CodeInvalidRequest = "INVALID_REQUEST"
	CodeValidation     = "VALIDATION_ERROR"
	CodeNotFound       = "NOT_FOUND"
	CodeForbidden      = "FORBIDDEN"
	CodeUnauthorized   = "UNAUTHORIZED"
	CodeConflict       = "CONFLICT"
	CodeInternal       = "INTERNAL_ERROR"
	CodeDatabase       = "DATABASE_ERROR"
	CodeRateLimited    = "RATE_LIMITED"
	CodeTenantMissing  = "TENANT_TRANSACTION_MISSING"
	CodeInvalidTenant  = "INVALID_TENANT_CONTEXT"
	CodeNotReady       = "NOT_READY"
)

// 身份与用户（user）
const (
	CodeInvalidCredentials = "INVALID_CREDENTIALS"
	CodeInvalidRefresh     = "INVALID_REFRESH_TOKEN"
	CodeRefreshReuse       = "REFRESH_REUSE_DETECTED"
	CodeMemberNotFound     = "MEMBER_NOT_FOUND"
)

// AI 与知识库（ai）
const (
	CodeModelConfigMissing = "MODEL_CONFIG_MISSING"
	CodeAIRetryExhausted   = "AI_RETRY_EXHAUSTED"
	CodeKnowledgeNotFound  = "KNOWLEDGE_BASE_NOT_FOUND"
	CodeDocumentNotFound   = "DOCUMENT_NOT_FOUND"
)

// 计费（billing）
const (
	CodeBillingPlanMissing = "BILLING_PLAN_MISSING"
)
