// Package response 统一成功响应与分页响应结构。
package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/pagination"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
)

// Envelope 是所有 JSON 响应的统一信封。
type Envelope struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
	TraceID string `json:"traceId"`
}

// Pagination 是分页元信息的别名。
type Pagination = pagination.Pagination

// PageData 是带分页元信息的列表数据别名。
type PageData[T any] = pagination.PageData[T]

// TraceID 返回当前请求的追踪 ID，缺失时生成新值。
func TraceID(c *gin.Context) string {
	if id := c.GetString(tenant.ContextRequestIDKey); id != "" {
		return id
	}
	return uuid.NewString()
}

// Write 写入统一信封格式的 JSON 响应。
func Write(c *gin.Context, status int, code, message string, data any) {
	c.JSON(status, Envelope{
		Code: code, Message: message, Data: data, TraceID: TraceID(c),
	})
}

// OK 写入成功响应。
func OK(c *gin.Context, status int, data any) {
	Write(c, status, "OK", "success", data)
}

// Created 写入 201 成功响应。
func Created(c *gin.Context, data any) {
	OK(c, http.StatusCreated, data)
}

// Error 写入失败响应。
func Error(c *gin.Context, status int, code, message string) {
	Write(c, status, code, message, nil)
}

// Page 写入带分页元信息的成功响应。
func Page[T any](c *gin.Context, items []T, page, pageSize int, total int64) {
	OK(c, http.StatusOK, PageData[T]{
		Items:      items,
		Pagination: pagination.New(page, pageSize, total),
	})
}
