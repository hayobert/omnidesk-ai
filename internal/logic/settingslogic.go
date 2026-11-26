// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"

	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/repo"
)

const maxSettingsBytes = 64 * 1024

var errInvalidSettings = errors.New("settings must be a JSON object")

// SettingsLogic 实现 settings 模块的业务逻辑。
type SettingsLogic struct {
	ctx  context.Context
	repo *repo.SettingsRepo
}

// NewSettingsLogic 构造每请求一份的 SettingsLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewSettingsLogic(ctx context.Context) *SettingsLogic {
	return &SettingsLogic{ctx: ctx, repo: repo.NewSettingsRepo()}
}

// normalizeSettings 校验设置必须是对象且大小受限，返回紧凑后的 JSON。
func normalizeSettings(raw json.RawMessage) (json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || len(trimmed) > maxSettingsBytes || trimmed[0] != '{' || !json.Valid(trimmed) {
		return nil, errInvalidSettings
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, trimmed); err != nil {
		return nil, errInvalidSettings
	}
	return json.RawMessage(compact.Bytes()), nil
}

// Get 读取当前租户的设置；尚未创建过设置时返回空对象。
func (l *SettingsLogic) Get() (contract.SettingsResponse, error) {
	scope, _ := tenant.FromContext(l.ctx)
	row, err := l.repo.TenantSettings(l.ctx, scope.DB, scope.TenantID)
	if err != nil {
		return contract.SettingsResponse{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load tenant settings", http.StatusInternalServerError, err)
	}
	if row == nil {
		return contract.SettingsResponse{Settings: json.RawMessage("{}")}, nil
	}
	return contract.SettingsResponse{Settings: row.Settings, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}, nil
}

// Update 整体替换当前租户的设置 JSON。
func (l *SettingsLogic) Update(raw json.RawMessage) (contract.SettingsResponse, error) {
	settings, err := normalizeSettings(raw)
	if err != nil {
		return contract.SettingsResponse{}, apperrors.New(apperrors.CodeInvalidInput, "settings must be a JSON object", http.StatusBadRequest)
	}
	scope, _ := tenant.FromContext(l.ctx)
	if err := l.repo.SaveTenantSettings(l.ctx, scope.DB, scope.TenantID, settings); err != nil {
		return contract.SettingsResponse{}, apperrors.Wrap(apperrors.CodeDatabase, "could not save tenant settings", http.StatusInternalServerError, err)
	}
	return l.Get()
}
