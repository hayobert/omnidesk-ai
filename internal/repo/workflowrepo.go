// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/workflow 定义的 WorkflowRepo 接口，
// 同时提供 internal/worker/workflow 所需查询。
package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// WorkflowRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type WorkflowRepo struct{}

// NewWorkflowRepo 构造 workflow 模块的 WorkflowRepo。
func NewWorkflowRepo() *WorkflowRepo { return &WorkflowRepo{} }

func (r *WorkflowRepo) ListDefinitions(ctx context.Context, tx *gorm.DB) ([]model.WorkflowDefinitionModel, error) {
	var rows []model.WorkflowDefinitionModel
	err := tx.WithContext(ctx).Order("updated_at DESC").Find(&rows).Error
	return rows, err
}

func (r *WorkflowRepo) CreateDefinition(ctx context.Context, tx *gorm.DB, item model.WorkflowDefinitionModel) error {
	return tx.WithContext(ctx).Create(&item).Error
}

// FindDefinition 记录不存在时返回 (nil, nil)。
func (r *WorkflowRepo) FindDefinition(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*model.WorkflowDefinitionModel, error) {
	var item model.WorkflowDefinitionModel
	err := tx.WithContext(ctx).Where("id=?", id).First(&item).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// FindDefinitionLocked 记录不存在时返回 (nil, nil)。
func (r *WorkflowRepo) FindDefinitionLocked(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*model.WorkflowDefinitionModel, error) {
	var item model.WorkflowDefinitionModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", id).First(&item).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *WorkflowRepo) SaveDefinition(ctx context.Context, tx *gorm.DB, item model.WorkflowDefinitionModel) error {
	return tx.WithContext(ctx).Save(&item).Error
}

func (r *WorkflowRepo) ArchiveDefinition(ctx context.Context, tx *gorm.DB, id uuid.UUID, now time.Time) (int64, error) {
	res := tx.WithContext(ctx).Model(&model.WorkflowDefinitionModel{}).Where("id = ? AND status <> ?", id, "archived").Updates(map[string]any{"status": "archived", "updated_at": now, "version": gorm.Expr("version+1")})
	return res.RowsAffected, res.Error
}

func (r *WorkflowRepo) ListRuns(ctx context.Context, tx *gorm.DB, workflowID uuid.UUID, limit, offset int) ([]model.WorkflowRunModel, error) {
	var rows []model.WorkflowRunModel
	err := tx.WithContext(ctx).Where("workflow_id=?", workflowID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, err
}

// FindRun 记录不存在时返回 (nil, nil)。
func (r *WorkflowRepo) FindRun(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*model.WorkflowRunModel, error) {
	var run model.WorkflowRunModel
	err := tx.WithContext(ctx).Where("id=?", id).First(&run).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &run, nil
}

func (r *WorkflowRepo) ListSteps(ctx context.Context, tx *gorm.DB, runID uuid.UUID) ([]model.WorkflowRunStepModel, error) {
	var rows []model.WorkflowRunStepModel
	err := tx.WithContext(ctx).Where("workflow_run_id=?", runID).Order("step_order ASC").Find(&rows).Error
	return rows, err
}

// FindRunLocked 记录不存在时返回 (nil, nil)。
func (r *WorkflowRepo) FindRunLocked(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*model.WorkflowRunModel, error) {
	var run model.WorkflowRunModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", id).First(&run).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &run, nil
}

func (r *WorkflowRepo) UpdateRun(ctx context.Context, tx *gorm.DB, run *model.WorkflowRunModel, updates map[string]any) error {
	return tx.WithContext(ctx).Model(run).Updates(updates).Error
}

// ---- worker 所需的查询；worker 使用根库并自行开启事务设置租户上下文 ----

func (r *WorkflowRepo) WithTenant(ctx context.Context, db *gorm.DB, tenantID uuid.UUID, fn func(tx *gorm.DB) error) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tenant.SetContext(tx, tenantID); err != nil {
			return err
		}
		return fn(tx)
	})
}

func (r *WorkflowRepo) FindActiveDefinitions(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, typ string) ([]model.WorkflowDefinitionModel, error) {
	var defs []model.WorkflowDefinitionModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND trigger_type=? AND status='active'", tenantID, typ).Order("created_at ASC").Find(&defs).Error
	return defs, err
}

func (r *WorkflowRepo) CreateRun(ctx context.Context, tx *gorm.DB, run model.WorkflowRunModel) error {
	return tx.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "workflow_id"}, {Name: "event_id"}},
		DoNothing: true,
	}).Create(&run).Error
}

func (r *WorkflowRepo) ClaimRun(ctx context.Context, db *gorm.DB) (contract.WorkflowClaimedRun, error) {
	var job contract.WorkflowClaimedRun
	err := db.WithContext(ctx).Raw("SELECT * FROM claim_workflow_run(?)", 300).Scan(&job).Error
	return job, err
}

// LoadRunLocked 记录不存在时返回 (nil, nil)。
func (r *WorkflowRepo) LoadRunLocked(ctx context.Context, tx *gorm.DB, tenantID, runID uuid.UUID) (*model.WorkflowRunModel, error) {
	var run model.WorkflowRunModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("tenant_id=? AND id=?", tenantID, runID).First(&run).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &run, nil
}

// FindRunByID 记录不存在时返回 (nil, nil)。
func (r *WorkflowRepo) FindRunByID(ctx context.Context, tx *gorm.DB, runID uuid.UUID) (*model.WorkflowRunModel, error) {
	var run model.WorkflowRunModel
	err := tx.WithContext(ctx).Where("id=?", runID).First(&run).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &run, nil
}

// FindStep 记录不存在时返回 (nil, nil)。
func (r *WorkflowRepo) FindStep(ctx context.Context, tx *gorm.DB, tenantID, runID uuid.UUID, stepOrder int) (*model.WorkflowRunStepModel, error) {
	var step model.WorkflowRunStepModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND workflow_run_id=? AND step_order=?", tenantID, runID, stepOrder).First(&step).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &step, nil
}

func (r *WorkflowRepo) CreateStep(ctx context.Context, tx *gorm.DB, step model.WorkflowRunStepModel) error {
	return tx.WithContext(ctx).Create(&step).Error
}

func (r *WorkflowRepo) UpdateStep(ctx context.Context, tx *gorm.DB, step *model.WorkflowRunStepModel, updates map[string]any) error {
	return tx.WithContext(ctx).Model(step).Updates(updates).Error
}

func (r *WorkflowRepo) LoadConversationContext(ctx context.Context, tx *gorm.DB, tenantID, convID uuid.UUID) (*contract.WorkflowConversationContext, error) {
	var row contract.WorkflowConversationContext
	err := tx.WithContext(ctx).Table("conversations").Where("tenant_id=? AND id=?", tenantID, convID).Take(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *WorkflowRepo) LoadCustomerEmail(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) (*string, error) {
	var customer struct {
		Email *string `gorm:"column:email"`
	}
	err := tx.WithContext(ctx).Table("customers").Select("email").Where("tenant_id=? AND id=?", tenantID, customerID).Take(&customer).Error
	return customer.Email, err
}

func (r *WorkflowRepo) LoadChannelType(ctx context.Context, tx *gorm.DB, tenantID, channelID uuid.UUID) (string, error) {
	var channel struct {
		Type string `gorm:"column:type"`
	}
	err := tx.WithContext(ctx).Table("channels").Select("type").Where("tenant_id=? AND id=?", tenantID, channelID).Take(&channel).Error
	return channel.Type, err
}

func (r *WorkflowRepo) LoadMessageContext(ctx context.Context, tx *gorm.DB, tenantID, messageID, convID uuid.UUID) (*contract.WorkflowMessageContext, error) {
	var row contract.WorkflowMessageContext
	err := tx.WithContext(ctx).Table("messages").Select("content,sender_type").Where("tenant_id=? AND id=? AND conversation_id=?", tenantID, messageID, convID).Take(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *WorkflowRepo) UpdateConversation(ctx context.Context, tx *gorm.DB, tenantID, convID uuid.UUID, updates map[string]any) (int64, error) {
	res := tx.WithContext(ctx).Table("conversations").Where("tenant_id=? AND id=?", tenantID, convID).Updates(updates)
	return res.RowsAffected, res.Error
}

func (r *WorkflowRepo) CountSupportTeam(ctx context.Context, tx *gorm.DB, tenantID, teamID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Table("support_teams").Where("tenant_id=? AND id=?", tenantID, teamID).Count(&count).Error
	return count, err
}

func (r *WorkflowRepo) SelectConversationStatus(ctx context.Context, tx *gorm.DB, tenantID, convID uuid.UUID) (string, error) {
	var status string
	err := tx.WithContext(ctx).Table("conversations").Select("status").Where("tenant_id=? AND id=?", tenantID, convID).Scan(&status).Error
	return status, err
}

func (r *WorkflowRepo) PickAvailableAgent(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, teamArg any) (contract.WorkflowPickedAgent, error) {
	query := `SELECT u.id FROM users u JOIN agent_presence p ON p.tenant_id=u.tenant_id AND p.user_id=u.id
   WHERE u.tenant_id=? AND u.status='active' AND p.status='available'
   AND EXISTS(SELECT 1 FROM support_team_members tm WHERE tm.tenant_id=u.tenant_id AND tm.user_id=u.id)
   AND (SELECT COUNT(*) FROM conversations c WHERE c.tenant_id=u.tenant_id AND c.assigned_user_id=u.id AND c.status IN ('open','pending')) < p.max_concurrent
   AND (?::uuid IS NULL OR EXISTS(SELECT 1 FROM support_team_members tm WHERE tm.tenant_id=u.tenant_id AND tm.user_id=u.id AND tm.team_id=?))
   ORDER BY (SELECT COUNT(*) FROM conversations c WHERE c.tenant_id=u.tenant_id AND c.assigned_user_id=u.id AND c.status IN ('open','pending')),p.updated_at,u.id LIMIT 1 FOR UPDATE OF u SKIP LOCKED`
	var picked contract.WorkflowPickedAgent
	err := tx.WithContext(ctx).Raw(query, tenantID, teamArg, teamArg).Scan(&picked).Error
	return picked, err
}

func (r *WorkflowRepo) CloseAssignments(ctx context.Context, tx *gorm.DB, now time.Time, tenantID, convID uuid.UUID) error {
	return tx.WithContext(ctx).Exec("UPDATE conversation_assignments SET unassigned_at=? WHERE tenant_id=? AND conversation_id=? AND unassigned_at IS NULL", now, tenantID, convID).Error
}

func (r *WorkflowRepo) InsertAssignment(ctx context.Context, tx *gorm.DB, id, tenantID, convID, agentID uuid.UUID, now time.Time) error {
	return tx.WithContext(ctx).Exec("INSERT INTO conversation_assignments(id,tenant_id,conversation_id,agent_id,assigned_at) VALUES(?,?,?,?,?)", id, tenantID, convID, agentID, now).Error
}

func (r *WorkflowRepo) SelectConversationCustomerID(ctx context.Context, tx *gorm.DB, tenantID, convID uuid.UUID) (uuid.UUID, error) {
	var customerID uuid.UUID
	err := tx.WithContext(ctx).Table("conversations").Select("customer_id").Where("tenant_id=? AND id=?", tenantID, convID).Scan(&customerID).Error
	return customerID, err
}

func (r *WorkflowRepo) InsertCustomerTagRelation(ctx context.Context, tx *gorm.DB, id, tenantID, customerID, tagID uuid.UUID, now time.Time) (int64, error) {
	res := tx.WithContext(ctx).Exec(`INSERT INTO customer_tag_relations(id,tenant_id,customer_id,tag_id,created_at)
   SELECT ?,?,?,id,? FROM customer_tags WHERE tenant_id=? AND id=? AND deleted_at IS NULL ON CONFLICT (tenant_id,customer_id,tag_id) DO NOTHING`, id, tenantID, customerID, now, tenantID, tagID)
	return res.RowsAffected, res.Error
}

func (r *WorkflowRepo) CountCustomerTag(ctx context.Context, tx *gorm.DB, tenantID, tagID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Table("customer_tags").Where("tenant_id=? AND id=? AND deleted_at IS NULL", tenantID, tagID).Count(&count).Error
	return count, err
}

func (r *WorkflowRepo) SelectCustomerLifecycleStage(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) (string, error) {
	var current string
	err := tx.WithContext(ctx).Table("customers").Select("lifecycle_stage").Where("tenant_id=? AND id=?", tenantID, customerID).Scan(&current).Error
	return current, err
}

func (r *WorkflowRepo) UpdateCustomerLifecycle(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID, stage string, now time.Time) error {
	return tx.WithContext(ctx).Table("customers").Where("tenant_id=? AND id=?", tenantID, customerID).Updates(map[string]any{"lifecycle_stage": stage, "lifecycle_updated_at": now, "updated_at": now}).Error
}

func (r *WorkflowRepo) InsertLifecycleEvent(ctx context.Context, tx *gorm.DB, id, tenantID, customerID uuid.UUID, current, stage string, now time.Time) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO customer_lifecycle_events(id,tenant_id,customer_id,from_stage,to_stage,reason,created_at) VALUES(?,?,?,?,?,'workflow automation',?)`, id, tenantID, customerID, current, stage, now).Error
}

func (r *WorkflowRepo) InsertTimelineEvent(ctx context.Context, tx *gorm.DB, id, tenantID, customerID uuid.UUID, title, current, stage string, now time.Time) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO customer_timeline_events(id,tenant_id,customer_id,actor_type,event_type,title,payload,occurred_at,created_at) VALUES(?,?,?,'system','lifecycle.changed',?,jsonb_build_object('from',?,'to',?),?,?)`, id, tenantID, customerID, title, current, stage, now, now).Error
}
