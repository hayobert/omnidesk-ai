// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
)

// CRMLogic 实现 crm 模块的业务逻辑。
type CRMLogic struct {
	ctx  context.Context
	repo *repo.CRMRepo
}

// NewCRMLogic 构造每请求一份的 CRMLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewCRMLogic(ctx context.Context) *CRMLogic {
	return &CRMLogic{ctx: ctx, repo: repo.NewCRMRepo()}
}

var lifecycleStages = map[string]bool{"new": true, "active": true, "at_risk": true, "dormant": true, "churned": true}

func validateSegment(c contract.CRMSegmentCriteria) error {
	if c.LifecycleStage != "" && !lifecycleStages[c.LifecycleStage] {
		return errors.New("invalid lifecycle_stage")
	}
	if c.TagID != "" {
		if _, err := uuid.Parse(c.TagID); err != nil {
			return errors.New("tag_id must be a UUID")
		}
	}
	if c.CreatedWithinDays < 0 || c.CreatedWithinDays > 3650 || c.InactiveDays < 0 || c.InactiveDays > 3650 {
		return errors.New("day filters must be between 0 and 3650")
	}
	return nil
}

func segmentWhere(c contract.CRMSegmentCriteria, segmentID uuid.UUID, args *[]any) string {
	clauses := []string{"cu.deleted_at IS NULL"}
	// 动态筛选条件单独收集，稍后与手工加入做 OR。
	dynamic := []string{}
	dynamicArgs := []any{}
	if c.LifecycleStage != "" {
		dynamic = append(dynamic, "cu.lifecycle_stage = ?")
		dynamicArgs = append(dynamicArgs, c.LifecycleStage)
	}
	if c.EmailPresent != nil {
		if *c.EmailPresent {
			dynamic = append(dynamic, "cu.email IS NOT NULL AND cu.email <> ''")
		} else {
			dynamic = append(dynamic, "(cu.email IS NULL OR cu.email = '')")
		}
	}
	if c.TagID != "" {
		dynamic = append(dynamic, "EXISTS (SELECT 1 FROM customer_tag_relations ctr WHERE ctr.tenant_id=cu.tenant_id AND ctr.customer_id=cu.id AND ctr.tag_id=?)")
		dynamicArgs = append(dynamicArgs, c.TagID)
	}
	if c.CreatedWithinDays > 0 {
		dynamic = append(dynamic, "cu.created_at >= now() - (?::int * interval '1 day')")
		dynamicArgs = append(dynamicArgs, c.CreatedWithinDays)
	}
	if c.InactiveDays > 0 {
		dynamic = append(dynamic, "COALESCE(cu.last_contact_at,cu.created_at) < now() - (?::int * interval '1 day')")
		dynamicArgs = append(dynamicArgs, c.InactiveDays)
	}

	if segmentID == uuid.Nil {
		if len(dynamic) > 0 {
			clauses = append(clauses, strings.Join(dynamic, " AND "))
			*args = append(*args, dynamicArgs...)
		}
		return strings.Join(clauses, " AND ")
	}

	// 手工移除的客户始终排除，即使仍命中动态条件。
	clauses = append(clauses, "NOT EXISTS (SELECT 1 FROM customer_segment_members csm_removed WHERE csm_removed.tenant_id=cu.tenant_id AND csm_removed.segment_id=? AND csm_removed.customer_id=cu.id AND csm_removed.included=false)")
	*args = append(*args, segmentID)
	// 手工加入的客户始终可见，即使不满足动态筛选条件。
	added := "EXISTS (SELECT 1 FROM customer_segment_members csm_added WHERE csm_added.tenant_id=cu.tenant_id AND csm_added.segment_id=? AND csm_added.customer_id=cu.id AND csm_added.included=true)"
	*args = append(*args, segmentID)
	if len(dynamic) > 0 {
		clauses = append(clauses, "("+added+" OR ("+strings.Join(dynamic, " AND ")+"))")
		*args = append(*args, dynamicArgs...)
	} else {
		clauses = append(clauses, added)
	}
	return strings.Join(clauses, " AND ")
}

func customerNotFound(err error) error {
	return apperrors.Wrap(apperrors.CodeCustomerNotFound, "customer not found", http.StatusNotFound, err)
}

func (l *CRMLogic) Timeline(customerID uuid.UUID) ([]model.CustomerTimelineEventModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	count, err := l.repo.CustomerCountForTimeline(l.ctx, tx, tenantID, customerID)
	if err != nil || count == 0 {
		return nil, customerNotFound(err)
	}
	rows, err := l.repo.Timeline(l.ctx, tx, tenantID, customerID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not load customer timeline", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *CRMLogic) ListAttributes(customerID uuid.UUID) ([]model.CustomerAttributeModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.ListAttributes(l.ctx, tx, tenantID, customerID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list customer attributes", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *CRMLogic) UpsertAttribute(userID *uuid.UUID, customerID uuid.UUID, key string, in contract.CRMAttributeInput) (model.CustomerAttributeModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	key = strings.TrimSpace(key)
	if key == "" || len(key) > 100 {
		return model.CustomerAttributeModel{}, apperrors.New(apperrors.CodeInvalidAttributeKey, "attribute key must be 1 to 100 characters", http.StatusBadRequest)
	}
	if len(in.Value) == 0 || !json.Valid(in.Value) {
		return model.CustomerAttributeModel{}, apperrors.New(apperrors.CodeInvalidRequest, "value must be valid JSON", http.StatusBadRequest)
	}
	count, err := l.repo.CustomerCountForAttribute(l.ctx, tx, tenantID, customerID)
	if err != nil || count == 0 {
		return model.CustomerAttributeModel{}, customerNotFound(err)
	}
	now := time.Now().UTC()
	item := model.CustomerAttributeModel{ID: uuid.New(), TenantID: tenantID, CustomerID: customerID, AttributeKey: key, Value: in.Value, CreatedBy: userID, UpdatedBy: userID, CreatedAt: now, UpdatedAt: now}
	if err := l.repo.UpsertAttributeSQL(l.ctx, tx, item, tenantID, in.Value); err != nil {
		return model.CustomerAttributeModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not save customer attribute", http.StatusInternalServerError, err)
	}
	reloaded, err := l.repo.AttributeByKey(l.ctx, tx, tenantID, customerID, key)
	if err != nil || reloaded == nil {
		return model.CustomerAttributeModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not reload customer attribute", http.StatusInternalServerError, err)
	}
	return *reloaded, nil
}

func (l *CRMLogic) DeleteAttribute(customerID uuid.UUID, key string) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	key = strings.TrimSpace(key)
	rows, err := l.repo.DeleteAttribute(l.ctx, tx, tenantID, customerID, key)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not delete customer attribute", http.StatusInternalServerError, err)
	}
	if rows == 0 {
		return apperrors.New(apperrors.CodeAttributeNotFound, "customer attribute not found", http.StatusNotFound)
	}
	return nil
}

func (l *CRMLogic) ListSegments() ([]contract.CRMSegmentView, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	rows, err := l.repo.ListSegments(l.ctx, tx)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list customer segments", http.StatusInternalServerError, err)
	}
	out := make([]contract.CRMSegmentView, 0, len(rows))
	for _, row := range rows {
		var criteria contract.CRMSegmentCriteria
		_ = json.Unmarshal(row.Criteria, &criteria)
		args := []any{}
		where := segmentWhere(criteria, row.ID, &args)
		count, err := l.repo.CountSegmentCustomers(l.ctx, tx, where, args)
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not count segment customers", http.StatusInternalServerError, err)
		}
		out = append(out, contract.CRMSegmentView{Segment: model.ToAPICustomerSegment(row), CustomerCount: count})
	}
	return out, nil
}

func (l *CRMLogic) CreateSegment(userID *uuid.UUID, in contract.CRMSegmentInput) (model.CustomerSegmentModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	if in.Name == "" || len(in.Name) > 120 || len(in.Description) > 500 {
		return model.CustomerSegmentModel{}, apperrors.New(apperrors.CodeInvalidSegment, "name or description is outside supported limits", http.StatusBadRequest)
	}
	if err := validateSegment(in.Criteria); err != nil {
		return model.CustomerSegmentModel{}, apperrors.New(apperrors.CodeInvalidSegment, err.Error(), http.StatusBadRequest)
	}
	raw, _ := json.Marshal(in.Criteria)
	now := time.Now().UTC()
	item := model.CustomerSegmentModel{ID: uuid.New(), TenantID: tenantID, Name: in.Name, Description: in.Description, Criteria: raw, CreatedBy: userID, CreatedAt: now, UpdatedAt: now}
	if err := l.repo.CreateSegment(l.ctx, tx, &item); err != nil {
		return model.CustomerSegmentModel{}, apperrors.Wrap(apperrors.CodeSegmentCreateFailed, "could not create segment; name may already exist", http.StatusConflict, err)
	}
	return item, nil
}

func (l *CRMLogic) DeleteSegment(id uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	rows, err := l.repo.ArchiveSegment(l.ctx, tx, id, time.Now().UTC())
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not archive segment", http.StatusInternalServerError, err)
	}
	if rows == 0 {
		return apperrors.New(apperrors.CodeSegmentNotFound, "segment not found", http.StatusNotFound)
	}
	return nil
}

func (l *CRMLogic) SegmentCustomers(id uuid.UUID) (contract.CRMSegmentCustomersView, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	seg, err := l.repo.SegmentByID(l.ctx, tx, id)
	if err != nil || seg == nil {
		return contract.CRMSegmentCustomersView{}, apperrors.Wrap(apperrors.CodeSegmentNotFound, "segment not found", http.StatusNotFound, err)
	}
	var criteria contract.CRMSegmentCriteria
	if err := json.Unmarshal(seg.Criteria, &criteria); err != nil {
		return contract.CRMSegmentCustomersView{}, apperrors.Wrap(apperrors.CodeInvalidSegmentData, "segment criteria are invalid", http.StatusInternalServerError, err)
	}
	args := []any{}
	where := segmentWhere(criteria, id, &args)
	rows, err := l.repo.SegmentCustomers(l.ctx, tx, where, args)
	if err != nil {
		return contract.CRMSegmentCustomersView{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load segment customers", http.StatusInternalServerError, err)
	}
	return contract.CRMSegmentCustomersView{Items: model.ToAPICustomers(rows), Count: len(rows), Limit: 500}, nil
}

// SetSegmentMembers 在动态筛选之外手工加入或排除客户。
func (l *CRMLogic) SetSegmentMembers(userID *uuid.UUID, segmentID uuid.UUID, customerIDs []uuid.UUID, included bool) (int, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if len(customerIDs) == 0 || len(customerIDs) > 500 {
		return 0, apperrors.New(apperrors.CodeInvalidRequest, "customer_ids must contain 1 to 500 IDs", http.StatusBadRequest)
	}
	unique := make([]uuid.UUID, 0, len(customerIDs))
	seen := map[uuid.UUID]bool{}
	for _, id := range customerIDs {
		if id == uuid.Nil {
			return 0, apperrors.New(apperrors.CodeInvalidRequest, "customer_ids contains an invalid ID", http.StatusBadRequest)
		}
		if !seen[id] {
			unique = append(unique, id)
			seen[id] = true
		}
	}
	seg, err := l.repo.SegmentByID(l.ctx, tx, segmentID)
	if err != nil {
		return 0, apperrors.Wrap(apperrors.CodeDatabase, "could not load segment", http.StatusInternalServerError, err)
	}
	if seg == nil {
		return 0, apperrors.New(apperrors.CodeSegmentNotFound, "segment not found", http.StatusNotFound)
	}
	count, err := l.repo.CountCustomersByIDs(l.ctx, tx, tenantID, unique)
	if err != nil {
		return 0, apperrors.Wrap(apperrors.CodeDatabase, "could not validate segment customers", http.StatusInternalServerError, err)
	}
	if count != int64(len(unique)) {
		return 0, apperrors.New(apperrors.CodeCustomerNotFound, "one or more customers were not found", http.StatusNotFound)
	}
	if err := l.repo.UpsertSegmentMembers(l.ctx, tx, tenantID, segmentID, userID, unique, included); err != nil {
		return 0, apperrors.Wrap(apperrors.CodeDatabase, "could not update segment customers", http.StatusInternalServerError, err)
	}
	return len(unique), nil
}

func (l *CRMLogic) ListFollowups(status string, assignee *uuid.UUID) ([]model.CustomerFollowupModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	rows, err := l.repo.ListFollowups(l.ctx, tx, status, assignee)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list follow-ups", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *CRMLogic) CreateFollowup(userID *uuid.UUID, customerIDFromPath *uuid.UUID, in contract.CRMFollowupInput) (model.CustomerFollowupModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if userID == nil {
		return model.CustomerFollowupModel{}, apperrors.New(apperrors.CodeInvalidIdentity, "user identity is required", http.StatusUnauthorized)
	}
	var customerID uuid.UUID
	if customerIDFromPath != nil {
		customerID = *customerIDFromPath
	} else {
		parsedCustomerID, err := uuid.Parse(in.CustomerID)
		if err != nil {
			return model.CustomerFollowupModel{}, apperrors.Wrap(apperrors.CodeInvalidCustomerId, "customer_id must be a UUID", http.StatusBadRequest, err)
		}
		customerID = parsedCustomerID
	}
	var assigneeCount int64
	var err error
	if in.AssignedUserID != "" {
		assigneeID, parseErr := uuid.Parse(in.AssignedUserID)
		if parseErr != nil {
			return model.CustomerFollowupModel{}, apperrors.Wrap(apperrors.CodeInvalidAssignee, "assigned_user_id must be a UUID", http.StatusBadRequest, parseErr)
		}
		assigneeCount, err = l.repo.ActiveUserCount(l.ctx, tx, assigneeID)
		if err != nil || assigneeCount == 0 {
			return model.CustomerFollowupModel{}, apperrors.Wrap(apperrors.CodeAssigneeNotFound, "active assignee not found in this workspace", http.StatusNotFound, err)
		}
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || len(in.Title) > 180 || len(in.Description) > 5000 {
		return model.CustomerFollowupModel{}, apperrors.New(apperrors.CodeInvalidFollowup, "title or description is invalid", http.StatusBadRequest)
	}
	if in.Priority == "" {
		in.Priority = "normal"
	}
	if in.Priority != "low" && in.Priority != "normal" && in.Priority != "high" && in.Priority != "urgent" {
		return model.CustomerFollowupModel{}, apperrors.New(apperrors.CodeInvalidPriority, "invalid priority", http.StatusBadRequest)
	}
	customerCount, err := l.repo.CustomerCountForFollowup(l.ctx, tx, customerID)
	if err != nil || customerCount == 0 {
		return model.CustomerFollowupModel{}, customerNotFound(err)
	}
	var assignee *uuid.UUID
	if in.AssignedUserID != "" {
		parsed, _ := uuid.Parse(in.AssignedUserID)
		assignee = &parsed
	}
	now := time.Now().UTC()
	item := model.CustomerFollowupModel{ID: uuid.New(), TenantID: tenantID, CustomerID: customerID, AssignedUserID: assignee, Title: in.Title, Description: in.Description, Status: "open", Priority: in.Priority, DueAt: in.DueAt, CreatedBy: *userID, CreatedAt: now, UpdatedAt: now}
	if err := l.repo.CreateFollowup(l.ctx, tx, &item); err != nil {
		return model.CustomerFollowupModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not create follow-up", http.StatusInternalServerError, err)
	}
	// 与历史行为一致：时间线写入失败不阻止跟进创建。
	_ = l.repo.InsertFollowupTimeline(l.ctx, tx, uuid.New(), tenantID, customerID, *userID, "创建跟进："+item.Title, now)
	return item, nil
}

func (l *CRMLogic) UpdateFollowupStatus(id uuid.UUID, in contract.CRMFollowupStatusInput) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	if in.Status != "open" && in.Status != "in_progress" && in.Status != "completed" && in.Status != "cancelled" {
		return apperrors.New(apperrors.CodeInvalidStatus, "invalid follow-up status", http.StatusBadRequest)
	}
	updates := map[string]any{"status": in.Status, "updated_at": time.Now().UTC()}
	if in.Status == "completed" {
		updates["completed_at"] = time.Now().UTC()
	} else {
		updates["completed_at"] = nil
	}
	rows, err := l.repo.UpdateFollowupStatus(l.ctx, tx, id, updates)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not update follow-up", http.StatusInternalServerError, err)
	}
	if rows == 0 {
		return apperrors.New(apperrors.CodeFollowupNotFound, "follow-up not found", http.StatusNotFound)
	}
	return nil
}

func (l *CRMLogic) UpdateLifecycle(userID *uuid.UUID, id uuid.UUID, in contract.CRMLifecycleInput) (*model.CustomerModel, *contract.CRMLifecycleResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if !lifecycleStages[in.Stage] {
		return nil, nil, apperrors.New(apperrors.CodeInvalidStage, "unsupported lifecycle stage", http.StatusBadRequest)
	}
	if len(in.Reason) > 255 {
		return nil, nil, apperrors.New(apperrors.CodeInvalidReason, "reason is too long", http.StatusBadRequest)
	}
	current, err := l.repo.CustomerByID(l.ctx, tx, id)
	if err != nil || current == nil {
		return nil, nil, customerNotFound(err)
	}
	if current.LifecycleStage == in.Stage {
		return current, nil, nil
	}
	now := time.Now().UTC()
	if err := l.repo.UpdateLifecycle(l.ctx, tx, id, in.Stage, now); err != nil {
		return nil, nil, apperrors.Wrap(apperrors.CodeDatabase, "could not update lifecycle", http.StatusInternalServerError, err)
	}
	var actor *uuid.UUID
	if userID != nil {
		actor = userID
	}
	from := current.LifecycleStage
	event := model.CustomerLifecycleEventModel{ID: uuid.New(), TenantID: tenantID, CustomerID: id, FromStage: &from, ToStage: in.Stage, Reason: strings.TrimSpace(in.Reason), ChangedBy: actor, CreatedAt: now}
	if err := l.repo.CreateLifecycleEvent(l.ctx, tx, &event); err != nil {
		return nil, nil, apperrors.Wrap(apperrors.CodeDatabase, "could not record lifecycle change", http.StatusInternalServerError, err)
	}
	// 与历史行为一致：时间线写入失败不阻止阶段更新。
	_ = l.repo.InsertLifecycleTimeline(l.ctx, tx, uuid.New(), tenantID, id, actor, from, in.Stage, now)
	return nil, &contract.CRMLifecycleResult{CustomerID: id, LifecycleStage: in.Stage, UpdatedAt: now}, nil
}

func (l *CRMLogic) OperationsOverview() (contract.CRMOperationsOverview, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	stages, err := l.repo.LifecycleStages(l.ctx, tx)
	if err != nil {
		return contract.CRMOperationsOverview{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load lifecycle overview", http.StatusInternalServerError, err)
	}
	followups, err := l.repo.FollowupStats(l.ctx, tx)
	if err != nil {
		return contract.CRMOperationsOverview{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load follow-up overview", http.StatusInternalServerError, err)
	}
	engagement, err := l.repo.EngagementStats(l.ctx, tx)
	if err != nil {
		return contract.CRMOperationsOverview{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load customer engagement metrics", http.StatusInternalServerError, err)
	}
	return contract.CRMOperationsOverview{Lifecycle: stages, Followups: followups, Engagement: engagement}, nil
}

func (l *CRMLogic) ListCustomerFollowups(customerID uuid.UUID) ([]model.CustomerFollowupModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	count, err := l.repo.CustomerCountForFollowup(l.ctx, tx, customerID)
	if err != nil || count == 0 {
		return nil, customerNotFound(err)
	}
	rows, err := l.repo.ListCustomerFollowups(l.ctx, tx, customerID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list customer follow-ups", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *CRMLogic) AssignCustomerOwner(customerID uuid.UUID, in contract.CRMOwnerInput) (any, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	var owner any
	if strings.TrimSpace(in.OwnerUserID) != "" {
		ownerID, err := uuid.Parse(in.OwnerUserID)
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeInvalidOwner, "owner_user_id must be a UUID", http.StatusBadRequest, err)
		}
		count, err := l.repo.ActiveUserCount(l.ctx, tx, ownerID)
		if err != nil || count == 0 {
			return nil, apperrors.Wrap(apperrors.CodeOwnerNotFound, "active owner not found in this workspace", http.StatusNotFound, err)
		}
		owner = ownerID
	}
	rows, err := l.repo.AssignOwner(l.ctx, tx, customerID, owner, time.Now().UTC())
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not assign customer owner", http.StatusInternalServerError, err)
	}
	if rows == 0 {
		return nil, customerNotFound(err)
	}
	return owner, nil
}
