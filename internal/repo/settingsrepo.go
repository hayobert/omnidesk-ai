// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则，租户事务由调用方通过 tx 传入以保证 RLS 上下文不被绕过。
package repo

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

// SettingsRepo 无状态；所有查询都使用调用方传入的租户事务。
type SettingsRepo struct{}

// NewSettingsRepo 构造 settings 模块的 SettingsRepo。
func NewSettingsRepo() *SettingsRepo { return &SettingsRepo{} }

// TenantSettings 读取租户设置；不存在时返回 (nil, nil)。
func (r *SettingsRepo) TenantSettings(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (*model.TenantSettingsModel, error) {
	var row model.TenantSettingsModel
	err := tx.WithContext(ctx).Where("tenant_id = ?", tenantID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// SaveTenantSettings 插入或整体替换租户设置 JSON，tenant_id 始终来自租户上下文。
func (r *SettingsRepo) SaveTenantSettings(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, settings json.RawMessage) error {
	return tx.WithContext(ctx).Exec(`
        INSERT INTO tenant_settings (tenant_id, settings)
        VALUES (?, ?::jsonb)
        ON CONFLICT (tenant_id) DO UPDATE
        SET settings = EXCLUDED.settings, updated_at = now()
    `, tenantID, string(settings)).Error
}
