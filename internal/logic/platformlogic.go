// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/pagination"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"gorm.io/gorm"
)

// PlatformLogic 实现 platform 模块的业务逻辑。
type PlatformLogic struct {
	ctx  context.Context
	repo *repo.PlatformRepo
}

// NewPlatformLogic 构造每请求一份的 PlatformLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewPlatformLogic(ctx context.Context) *PlatformLogic {
	return &PlatformLogic{ctx: ctx, repo: repo.NewPlatformRepo()}
}

func decodeJSON(raw []byte) any {
	var value any
	if len(raw) == 0 {
		return map[string]any{}
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		return map[string]any{}
	}
	return value
}

func (l *PlatformLogic) Overview(db *gorm.DB) (any, error) {
	raw, err := l.repo.Overview(l.ctx, db)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodePlatformQueryFailed, "could not load platform overview", http.StatusInternalServerError, err)
	}
	return decodeJSON([]byte(raw)), nil
}

func (l *PlatformLogic) ListTenants(db *gorm.DB, query, status string, page, size int) ([]contract.PlatformTenantRow, int64, error) {
	if status != "" && status != "active" && status != "suspended" && status != "pending" {
		return nil, 0, apperrors.New(apperrors.CodeInvalidStatus, "unsupported tenant status", http.StatusBadRequest)
	}
	total, err := l.repo.CountTenants(l.ctx, db, query, status)
	if err != nil {
		return nil, 0, apperrors.Wrap(apperrors.CodePlatformQueryFailed, "could not count tenants", http.StatusInternalServerError, err)
	}
	rows, err := l.repo.ListTenants(l.ctx, db, query, status, size, pagination.Offset(page, size))
	if err != nil {
		return nil, 0, apperrors.Wrap(apperrors.CodePlatformQueryFailed, "could not list tenants", http.StatusInternalServerError, err)
	}
	return rows, total, nil
}

func (l *PlatformLogic) UpdateTenant(db *gorm.DB, id uuid.UUID, status, planCode, actor, ipText, userAgent string) (any, error) {
	if status != "active" && status != "suspended" && status != "pending" {
		return nil, apperrors.New(apperrors.CodeInvalidStatus, "unsupported tenant status", http.StatusBadRequest)
	}
	if planCode == "" || len(planCode) > 64 {
		return nil, apperrors.New(apperrors.CodeInvalidPlan, "plan_code is invalid", http.StatusBadRequest)
	}
	raw, err := l.repo.UpdateTenant(l.ctx, db, id, status, planCode, actor, ipText, userAgent)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeTenantUpdateFailed, "tenant update failed; verify tenant and active plan", http.StatusBadRequest, err)
	}
	return decodeJSON([]byte(raw)), nil
}

func (l *PlatformLogic) ListPlans(db *gorm.DB) ([]any, error) {
	rows, err := l.repo.ListPlans(l.ctx, db)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodePlatformQueryFailed, "could not list plans", http.StatusInternalServerError, err)
	}
	out := make([]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, decodeJSON(row))
	}
	return out, nil
}

func (l *PlatformLogic) TenantUsage(db *gorm.DB, id uuid.UUID) (any, error) {
	raw, err := l.repo.TenantUsage(l.ctx, db, id)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeTenantUsageNotFound, "tenant usage is unavailable", http.StatusNotFound, err)
	}
	return decodeJSON([]byte(raw)), nil
}

func (l *PlatformLogic) Audit(db *gorm.DB, limit int) ([]any, error) {
	rows, err := l.repo.ListAudit(l.ctx, db, limit)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodePlatformQueryFailed, "could not list platform audit events", http.StatusInternalServerError, err)
	}
	out := make([]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, decodeJSON(row))
	}
	return out, nil
}
