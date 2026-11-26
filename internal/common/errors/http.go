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
	message := appErr.Message
	if message == "" {
		message = MessageFor(appErr.Code)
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
