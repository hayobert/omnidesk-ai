// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// SettingsHandler 提供当前租户的 tenant_settings JSON 读写接口。
type SettingsHandler struct{}

// NewSettingsHandler 构造 settings 模块的 SettingsHandler。
func NewSettingsHandler() *SettingsHandler { return &SettingsHandler{} }

// Get 返回当前租户的设置。
func (h *SettingsHandler) Get(c *gin.Context) {
	l := logic.NewSettingsLogic(c.Request.Context())
	out, err := l.Get()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, out)
}

// Put 整体替换当前租户的设置。
func (h *SettingsHandler) Put(c *gin.Context) {
	l := logic.NewSettingsLogic(c.Request.Context())
	var req contract.SettingsUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidInput, "settings must be a JSON object", http.StatusBadRequest))
		return
	}
	out, err := l.Update(req.Settings)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, out)
}
