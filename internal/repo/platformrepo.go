// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/platform 定义的 PlatformRepo 接口。
// 平台接口是跨租户的全局查询，db 由 handler 传入（不经过租户事务）。
package repo

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"gorm.io/gorm"
)

// PlatformRepo 无状态；跨租户查询使用调用方传入的全局 db 句柄。
type PlatformRepo struct{}

// NewPlatformRepo 构造 platform 模块的 PlatformRepo。
func NewPlatformRepo() *PlatformRepo { return &PlatformRepo{} }

// Overview 把 JSONB 扫描进 string：扫描进 []byte 会被 GORM 当作行切片处理。
func (r *PlatformRepo) Overview(ctx context.Context, db *gorm.DB) (string, error) {
	var raw string
	err := db.WithContext(ctx).Raw("SELECT platform_overview()::text").Scan(&raw).Error
	return raw, err
}

func (r *PlatformRepo) CountTenants(ctx context.Context, db *gorm.DB, query, status string) (int64, error) {
	var total int64
	err := db.WithContext(ctx).Raw("SELECT platform_count_tenants(?,?)", query, status).Scan(&total).Error
	return total, err
}

func (r *PlatformRepo) ListTenants(ctx context.Context, db *gorm.DB, query, status string, size, offset int) ([]contract.PlatformTenantRow, error) {
	var rows []contract.PlatformTenantRow
	err := db.WithContext(ctx).Raw("SELECT * FROM platform_list_tenants(?,?,?,?)", query, status, size, offset).Scan(&rows).Error
	return rows, err
}

func (r *PlatformRepo) UpdateTenant(ctx context.Context, db *gorm.DB, id uuid.UUID, status, planCode, actor, ipText, userAgent string) (string, error) {
	var raw string
	err := db.WithContext(ctx).Raw(
		"SELECT platform_update_tenant(?,?,?, ?, NULLIF(?, '')::inet, ?)::text",
		id, status, planCode, actor, ipText, userAgent,
	).Scan(&raw).Error
	return raw, err
}

func (r *PlatformRepo) ListPlans(ctx context.Context, db *gorm.DB) ([]json.RawMessage, error) {
	var rows []json.RawMessage
	err := db.WithContext(ctx).Raw("SELECT platform_list_plans()").Scan(&rows).Error
	return rows, err
}

func (r *PlatformRepo) TenantUsage(ctx context.Context, db *gorm.DB, id uuid.UUID) (string, error) {
	var raw string
	err := db.WithContext(ctx).Raw("SELECT platform_tenant_usage(?)::text", id).Scan(&raw).Error
	return raw, err
}

func (r *PlatformRepo) ListAudit(ctx context.Context, db *gorm.DB, limit int) ([]json.RawMessage, error) {
	var rows []json.RawMessage
	err := db.WithContext(ctx).Raw("SELECT platform_list_audit(?)", limit).Scan(&rows).Error
	return rows, err
}
