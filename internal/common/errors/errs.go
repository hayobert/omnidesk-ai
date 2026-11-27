// Package errors 定义统一的应用错误类型、错误码与错误提示。
// 业务逻辑返回 AppError，HTTP 层通过 AbortWithError 映射为统一响应，
// 避免每个 handler 各自拼装状态码、code 与 message。
package errors

import "fmt"

// AppError 是跨层传递的应用错误。Message/Cause 仅用于内部日志，不对外暴露；
// 只有显式设置的 PublicMessage 才能覆盖对外默认文案。
type AppError struct {
	Code          string
	Message       string
	Status        int
	Cause         error
	PublicMessage string
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error { return e.Cause }

// New 构造一个应用错误。message 仅作为内部诊断信息，不会直接进入响应。
func New(code, message string, status int) *AppError {
	return &AppError{Code: code, Message: message, Status: status}
}

// Wrap 在应用错误上附加底层原因。message 仅作为内部诊断信息，不会直接进入响应。
func Wrap(code, message string, status int, cause error) *AppError {
	return &AppError{Code: code, Message: message, Status: status, Cause: cause}
}

// NewPublic 构造一个应用错误，并把 message 显式标记为可对外展示的安全文案。
// 只传入字面量/固定文案，禁止传入 err.Error()、SQL 或任何运行时内部数据。
func NewPublic(code, message string, status int) *AppError {
	return New(code, message, status).WithPublicMessage(message)
}

// WrapPublic 是 Wrap 的对外文案版本，使用方式与 NewPublic 相同。
func WrapPublic(code, message string, status int, cause error) *AppError {
	return Wrap(code, message, status, cause).WithPublicMessage(message)
}

// WithPublicMessage 设置可对外展示的安全文案，返回自身以便链式调用。
func (e *AppError) WithPublicMessage(message string) *AppError {
	e.PublicMessage = message
	return e
}
