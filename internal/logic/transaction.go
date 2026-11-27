package logic

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/infra"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"gorm.io/gorm"
)

// WithTenantTx 在带 RLS 上下文的短事务中执行 fn。
//
// 事务的开启、租户上下文设置、提交与回滚都收敛在 logic 层：
// handler 只负责解析请求和封装响应，不再持有 *gorm.DB 生命周期。
// fn 返回的 error 直接透传；commit 失败会替换之前的成功结果。
func WithTenantTx(ctx context.Context, tenantID uuid.UUID, beginMessage, commitMessage string, fn func(txCtx context.Context) error) error {
	return withTenantTxOn(ctx, infra.From(ctx).DB, tenantID, beginMessage, commitMessage, fn)
}

// withTenantTxOn 与 WithTenantTx 相同，但使用调用方显式传入的 DB（如 SSE 中间件）。
func withTenantTxOn(ctx context.Context, db *gorm.DB, tenantID uuid.UUID, beginMessage, commitMessage string, fn func(txCtx context.Context) error) error {
	if db == nil {
		return apperrors.NewPublic(apperrors.CodeDatabase, "database is not configured", http.StatusInternalServerError)
	}
	tx := db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return apperrors.WrapPublic(apperrors.CodeDatabase, beginMessage, http.StatusInternalServerError, tx.Error)
	}
	if err := tenant.SetContext(tx, tenantID); err != nil {
		_ = tx.Rollback().Error
		return apperrors.WrapPublic(apperrors.CodeTenantContextError, "could not establish tenant context", http.StatusInternalServerError, err)
	}
	if err := fn(tenant.WithScope(ctx, tenant.Scope{DB: tx, TenantID: tenantID})); err != nil {
		_ = tx.Rollback().Error
		return err
	}
	if err := tx.Commit().Error; err != nil {
		return apperrors.WrapPublic(apperrors.CodeDatabase, commitMessage, http.StatusInternalServerError, err)
	}
	return nil
}
