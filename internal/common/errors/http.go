package errors

import (
	stderrors "errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
)

// AbortWithError 将任意 error 映射为统一响应信封。
// 非 AppError（含 panic 恢复传入的错误）统一按 500 内部错误处理。
func AbortWithError(c *gin.Context, err error) {
	if err == nil {
		return
	}
	var appErr *AppError
	if !stderrors.As(err, &appErr) {
		appErr = New(CodeInternal, MessageFor(CodeInternal), http.StatusInternalServerError)
	}
	// 默认只输出由 code 派生的安全文案；只有显式标记为 PublicMessage 的
	// 字面量才能覆盖。Message/Cause/err.Error() 永远不会进入响应。
	message := MessageFor(appErr.Code)
	if appErr.PublicMessage != "" {
		message = appErr.PublicMessage
	}
	status := appErr.Status
	if status == 0 {
		status = http.StatusInternalServerError
	}
	traceID := c.GetString(tenant.ContextRequestIDKey)
	if traceID == "" {
		traceID = uuid.NewString()
	}
	c.JSON(status, gin.H{
		"code":    appErr.Code,
		"message": message,
		"data":    nil,
		"traceId": traceID,
	})
	c.Abort()
}
