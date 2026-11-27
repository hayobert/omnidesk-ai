// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// invalidTenantCode 保留历史对外错误码 "INVALID_TENANT"；
// common/errors 中只有 CodeInvalidTenant="INVALID_TENANT_CONTEXT"，语义不同，故保留字面量。
const invalidTenantCode = "INVALID_TENANT"

// AttachmentHandler 是 attachment 模块的 HTTP 层，负责请求解析与响应封装。
type AttachmentHandler struct{}

// New 构造 attachment 模块的 HTTP handler；带 RLS 上下文的事务由 logic 层开启。
func NewAttachmentHandler() *AttachmentHandler { return &AttachmentHandler{} }

func (h *AttachmentHandler) requireStorage(c *gin.Context) bool {
	l := logic.NewAttachmentLogic(c.Request.Context())

	if !l.StorageConfigured() {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeStorageNotConfigured, "object storage is not configured", http.StatusServiceUnavailable))
		return false
	}
	return true
}

func (h *AttachmentHandler) ListConversation(c *gin.Context) {
	l := logic.NewAttachmentLogic(c.Request.Context())

	conversationID, err := commonhttp.PathUUIDErr(c, "conversationID", apperrors.CodeInvalidConversation, "conversation id is invalid")
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	items, err := l.ListConversation(conversationID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newAttachmentItems(items))
}

func (h *AttachmentHandler) Upload(c *gin.Context) {
	l := logic.NewAttachmentLogic(c.Request.Context())

	if !h.requireStorage(c) {
		return
	}
	conversationID, err := commonhttp.PathUUIDErr(c, "conversationID", apperrors.CodeInvalidConversation, "conversation id is invalid")
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	messageID, err := commonhttp.PathUUIDErr(c, "messageID", apperrors.CodeInvalidMessage, "message id is invalid")
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	if err := l.VerifyMessage(conversationID, messageID); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	file, closeFile, err := uploadFile(c)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	defer closeFile()
	uploaded, err := l.Upload(conversationID, messageID, file)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newUploadResponse(uploaded))
}

func (h *AttachmentHandler) Download(c *gin.Context) {
	l := logic.NewAttachmentLogic(c.Request.Context())

	if !h.requireStorage(c) {
		return
	}
	id, err := commonhttp.PathUUIDErr(c, "attachmentID", apperrors.CodeInvalidAttachment, "attachment id is invalid")
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	downloaded, err := l.Download(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	defer downloaded.Object.Close()
	writeAttachment(c, downloaded, "attachment")
}

// UploadVisitor 在 visitor token 校验后于 HTTP 层开启带 RLS 的事务，
// 再由 logic 在对象写入前复核会话与消息归属。
func (h *AttachmentHandler) UploadVisitor(c *gin.Context) {
	if !h.requireStorage(c) {
		return
	}
	tenantID, err := uuid.Parse(c.GetString(tenant.ContextVisitorTenantID))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidVisitorToken, "visitor tenant is invalid", http.StatusUnauthorized))
		return
	}
	channelID, err := uuid.Parse(c.GetString(tenant.ContextVisitorChannelID))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidVisitorToken, "visitor channel is invalid", http.StatusUnauthorized))
		return
	}
	customerID, err := uuid.Parse(c.GetString(tenant.ContextVisitorCustomerID))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidVisitorToken, "visitor customer is invalid", http.StatusUnauthorized))
		return
	}
	conversationID, err := uuid.Parse(c.Param("conversationID"))
	if err != nil || conversationID.String() != c.GetString(tenant.ContextVisitorConversationID) {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeVisitorConversationMismatch, "visitor token does not grant access to this conversation", http.StatusForbidden))
		return
	}
	messageID, err := commonhttp.PathUUIDErr(c, "messageID", apperrors.CodeInvalidMessage, "message id is invalid")
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	l := logic.NewAttachmentLogic(c.Request.Context())
	uploaded, err := l.UploadVisitorTx(tenantID, conversationID, channelID, customerID, messageID, func() (contract.AttachmentUploadFile, func(), error) {
		return uploadFile(c)
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newUploadResponse(uploaded))
}

func (h *AttachmentHandler) DownloadVisitor(c *gin.Context) {
	if !h.requireStorage(c) {
		return
	}
	tenantID, err := uuid.Parse(c.GetString(tenant.ContextVisitorTenantID))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidVisitorToken, "visitor tenant is invalid", http.StatusUnauthorized))
		return
	}
	conversationID, err := uuid.Parse(c.Param("conversationID"))
	if err != nil || conversationID.String() != c.GetString(tenant.ContextVisitorConversationID) {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeVisitorConversationMismatch, "visitor token does not grant access to this conversation", http.StatusForbidden))
		return
	}
	attachmentID, err := commonhttp.PathUUIDErr(c, "attachmentID", apperrors.CodeInvalidAttachment, "attachment id is invalid")
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	l := logic.NewAttachmentLogic(c.Request.Context())
	downloaded, err := l.DownloadVisitorTx(tenantID, conversationID, attachmentID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	defer downloaded.Object.Close()
	writeAttachment(c, downloaded, "inline")
}

func writeAttachment(c *gin.Context, downloaded contract.AttachmentDownloadResult, disposition string) {
	row := downloaded.Row
	c.Header("Content-Type", row.MimeType)
	c.Header("Content-Length", fmt.Sprintf("%d", row.FileSize))
	c.Header("Content-Disposition", fmt.Sprintf("%s; filename*=UTF-8''%s", disposition, url.PathEscape(row.Filename)))
	c.Header("X-Content-Type-Options", "nosniff")
	if disposition == "inline" {
		c.Header("Cache-Control", "private, no-store")
	}
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, downloaded.Object)
}

const maxAttachmentSize = 20 << 20 // 20 MiB

// uploadFile 读取 multipart 文件字段，返回给 logic 的内容和关闭函数。
func uploadFile(c *gin.Context) (contract.AttachmentUploadFile, func(), error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAttachmentSize+(1<<20))
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		return contract.AttachmentUploadFile{}, func() {}, apperrors.NewPublic(apperrors.CodeFileRequired, "multipart field 'file' is required", http.StatusBadRequest)
	}
	return contract.AttachmentUploadFile{File: file, Filename: header.Filename, Size: header.Size}, func() { _ = file.Close() }, nil
}

func newAttachmentItems(rows []contract.AttachmentAttachmentItem) []contract.AttachmentItemResponse {
	if rows == nil {
		return nil
	}
	out := make([]contract.AttachmentItemResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, contract.AttachmentItemResponse{
			ID: row.ID, MessageID: row.MessageID, Filename: row.Filename,
			MimeType: row.MimeType, FileSize: row.FileSize, CreatedAt: row.CreatedAt,
		})
	}
	return out
}

func newUploadResponse(result contract.AttachmentUploadResult) contract.UploadResponse {
	return contract.UploadResponse{
		ID: result.ID, MessageID: result.MessageID, Filename: result.Filename,
		MimeType: result.MimeType, FileSize: result.FileSize, ChecksumSHA256: result.ChecksumSHA256,
	}
}
