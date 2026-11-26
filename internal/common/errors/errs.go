// Package errors 定义统一的应用错误类型、错误码与错误提示。
// 业务逻辑返回 AppError，HTTP 层通过 AbortWithError 映射为统一响应，
// 避免每个 handler 各自拼装状态码、code 与 message。
package errors

import "fmt"

// AppError 是跨层传递的应用错误。Cause 仅用于内部日志，不对外暴露。
type AppError struct {
	Code    string
	Message string
	Status  int
	Cause   error
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error { return e.Cause }

// New 构造一个应用错误。
func New(code, message string, status int) *AppError {
	return &AppError{Code: code, Message: message, Status: status}
}

// Wrap 在应用错误上附加底层原因。
func Wrap(code, message string, status int, cause error) *AppError {
	return &AppError{Code: code, Message: message, Status: status, Cause: cause}
}
