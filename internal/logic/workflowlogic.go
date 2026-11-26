// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/pagination"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"gorm.io/gorm"
)

// WorkflowLogic 持有业务规则所需的依赖。
type WorkflowLogic struct {
	ctx  context.Context
	repo *repo.WorkflowRepo
}

// NewWorkflowLogic 构造每请求一份的 WorkflowLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewWorkflowLogic(ctx context.Context) *WorkflowLogic {
	return &WorkflowLogic{ctx: ctx, repo: repo.NewWorkflowRepo()}
}

var supportedTriggers = map[string]bool{
	"conversation.created": true, "message.received": true, "message.queued": true,
	"conversation.status_changed": true, "conversation.priority_changed": true,
	"conversation.assigned": true, "conversation.unassigned": true, "conversation.transferred": true,
}
var supportedActions = map[string]bool{
	"set_priority": true, "set_status": true, "set_handling_mode": true,
	"assign_to_team": true, "auto_assign": true, "add_customer_tag": true, "set_customer_lifecycle": true,
}
var supportedFields = map[string]bool{
	"event.type":          true,
	"conversation.status": true, "conversation.priority": true,
	"conversation.handling_mode": true, "conversation.assigned_user_id": true,
	"channel.type": true, "customer.email": true, "message.content": true, "message.sender_type": true,
}
var supportedOperators = map[string]bool{
	"eq": true, "neq": true, "gt": true, "gte": true, "lt": true, "lte": true, "contains": true, "in": true,
}

// SupportedTrigger 供 worker 过滤事件类型（与原 supportedTriggers 同一份规则）。
func SupportedTrigger(typ string) bool { return supportedTriggers[typ] }

func number(v any) (float64, bool) { n, ok := v.(float64); return n, ok }
func stringValue(v any) string     { s, _ := v.(string); return s }

// Number / StringValue 供 worker 复用与历史行为一致的 JSON 数值/字符串取值行为。
func Number(v any) (float64, bool) { return number(v) }

// StringValue 把工作流条件值安全地转换为字符串。
func StringValue(v any) string { return stringValue(v) }

func validateDefinition(in *contract.WorkflowDefinitionInput, creating bool) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	if in.Name == "" || len(in.Name) > 160 || len(in.Description) > 1000 {
		return errors.New("name and description are outside supported limits")
	}
	if !supportedTriggers[in.TriggerType] {
		return errors.New("unsupported trigger_type")
	}
	if creating && in.Status == "" {
		in.Status = "draft"
	}
	if in.Status != "" && in.Status != "draft" && in.Status != "active" && in.Status != "paused" {
		return errors.New("status must be draft, active or paused")
	}
	if in.Conditions == nil {
		in.Conditions = []contract.WorkflowCondition{}
	}
	if len(in.Conditions) > 20 {
		return errors.New("at most 20 conditions are allowed")
	}
	if len(in.Actions) < 1 || len(in.Actions) > 10 {
		return errors.New("a workflow must contain between 1 and 10 actions")
	}
	for _, c := range in.Conditions {
		if !supportedFields[c.Field] || !supportedOperators[c.Operator] || len(c.Value) == 0 || !json.Valid(c.Value) {
			return errors.New("condition contains an unsupported field, operator or value")
		}
	}
	for _, a := range in.Actions {
		if !supportedActions[a.Type] || len(a.Config) == 0 || !json.Valid(a.Config) {
			return errors.New("action contains an unsupported type or invalid config")
		}
		var cfg map[string]any
		if json.Unmarshal(a.Config, &cfg) != nil || cfg == nil {
			return errors.New("action config must be a JSON object")
		}
		switch a.Type {
		case "set_priority":
			n, ok := number(cfg["priority"])
			if !ok || n < 0 || n > 5 || n != float64(int(n)) {
				return errors.New("set_priority requires integer priority from 0 to 5")
			}
		case "set_status":
			v, _ := cfg["status"].(string)
			if v != "open" && v != "pending" && v != "resolved" && v != "closed" {
				return errors.New("set_status requires a valid status")
			}
		case "set_handling_mode":
			v, _ := cfg["mode"].(string)
			if v != "ai" && v != "human" {
				return errors.New("set_handling_mode requires mode ai or human")
			}
		case "assign_to_team":
			v, _ := cfg["team_id"].(string)
			if _, err := uuid.Parse(v); err != nil {
				return errors.New("assign_to_team requires a valid team_id")
			}
		case "auto_assign":
			if v, ok := cfg["team_id"]; ok {
				if _, err := uuid.Parse(stringValue(v)); err != nil {
					return errors.New("auto_assign team_id must be a UUID")
				}
			}
		case "add_customer_tag":
			v, _ := cfg["tag_id"].(string)
			if _, err := uuid.Parse(v); err != nil {
				return errors.New("add_customer_tag requires a valid tag_id")
			}
		case "set_customer_lifecycle":
			v, _ := cfg["stage"].(string)
			if v != "new" && v != "active" && v != "at_risk" && v != "dormant" && v != "churned" {
				return errors.New("set_customer_lifecycle requires a supported customer stage")
			}
		}
	}
	return nil
}

// 下面两个镜像结构只为保持写入 JSONB 的字段名与历史格式完全一致（dto 禁止 tag）。
type conditionJSON struct {
	Field    string          `json:"field"`
	Operator string          `json:"operator"`
	Value    json.RawMessage `json:"value"`
}
type actionJSON struct {
	Type   string          `json:"type"`
	Config json.RawMessage `json:"config"`
}

// MarshalConditions 序列化工作流触发条件为 JSON。
func MarshalConditions(in []contract.WorkflowCondition) json.RawMessage {
	out := make([]conditionJSON, len(in))
	for i, c := range in {
		out[i] = conditionJSON{Field: c.Field, Operator: c.Operator, Value: c.Value}
	}
	b, _ := json.Marshal(out)
	return b
}

// MarshalActions 序列化工作流动作为 JSON。
func MarshalActions(in []contract.WorkflowAction) json.RawMessage {
	out := make([]actionJSON, len(in))
	for i, a := range in {
		out[i] = actionJSON{Type: a.Type, Config: a.Config}
	}
	b, _ := json.Marshal(out)
	return b
}

// UnmarshalConditions 反序列化工作流触发条件。
func UnmarshalConditions(raw json.RawMessage) ([]contract.WorkflowCondition, error) {
	var rows []conditionJSON
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	out := make([]contract.WorkflowCondition, 0, len(rows))
	for _, r := range rows {
		out = append(out, contract.WorkflowCondition{Field: r.Field, Operator: r.Operator, Value: r.Value})
	}
	return out, nil
}

// UnmarshalActions 反序列化工作流动作。
func UnmarshalActions(raw json.RawMessage) ([]contract.WorkflowAction, error) {
	var rows []actionJSON
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	out := make([]contract.WorkflowAction, 0, len(rows))
	for _, r := range rows {
		out = append(out, contract.WorkflowAction{Type: r.Type, Config: r.Config})
	}
	return out, nil
}

func (l *WorkflowLogic) List() ([]model.WorkflowDefinitionModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	rows, err := l.repo.ListDefinitions(l.ctx, tx)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list workflows", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *WorkflowLogic) Create(userID uuid.UUID, in contract.WorkflowDefinitionInput) (model.WorkflowDefinitionModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if err := validateDefinition(&in, true); err != nil {
		return model.WorkflowDefinitionModel{}, apperrors.New(apperrors.CodeInvalidWorkflow, err.Error(), http.StatusBadRequest)
	}
	now := time.Now().UTC()
	desc := in.Description
	item := model.WorkflowDefinitionModel{
		ID: uuid.New(), TenantID: tenantID, Name: in.Name, Description: &desc, Status: in.Status,
		TriggerType: in.TriggerType, Conditions: MarshalConditions(in.Conditions), Actions: MarshalActions(in.Actions),
		Version: 1, CreatedBy: userID, UpdatedBy: userID, CreatedAt: now, UpdatedAt: now,
	}
	if err := l.repo.CreateDefinition(l.ctx, tx, item); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return model.WorkflowDefinitionModel{}, apperrors.Wrap(apperrors.CodeWorkflowNameExists, "workflow name already exists", http.StatusConflict, err)
		}
		return model.WorkflowDefinitionModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not create workflow", http.StatusInternalServerError, err)
	}
	return item, nil
}

func (l *WorkflowLogic) Get(id uuid.UUID) (model.WorkflowDefinitionModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	item, err := l.repo.FindDefinition(l.ctx, tx, id)
	if err != nil {
		return model.WorkflowDefinitionModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load workflow", http.StatusInternalServerError, err)
	}
	if item == nil {
		return model.WorkflowDefinitionModel{}, apperrors.New(apperrors.CodeWorkflowNotFound, "workflow not found", http.StatusNotFound)
	}
	return *item, nil
}

func (l *WorkflowLogic) Update(id, userID uuid.UUID, in contract.WorkflowDefinitionInput) (model.WorkflowDefinitionModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	if err := validateDefinition(&in, false); err != nil {
		return model.WorkflowDefinitionModel{}, apperrors.New(apperrors.CodeInvalidWorkflow, err.Error(), http.StatusBadRequest)
	}
	item, err := l.repo.FindDefinitionLocked(l.ctx, tx, id)
	if err != nil {
		return model.WorkflowDefinitionModel{}, apperrors.Wrap(apperrors.CodeWorkflowNotFound, "workflow not found", http.StatusNotFound, err)
	}
	if item == nil {
		return model.WorkflowDefinitionModel{}, apperrors.New(apperrors.CodeWorkflowNotFound, "workflow not found", http.StatusNotFound)
	}
	if item.Status == "archived" {
		return model.WorkflowDefinitionModel{}, apperrors.New(apperrors.CodeWorkflowArchived, "archived workflow cannot be edited", http.StatusConflict)
	}
	if in.Status == "" {
		in.Status = item.Status
	}
	item.Name = in.Name
	item.Description = &in.Description
	item.Status = in.Status
	item.TriggerType = in.TriggerType
	item.Conditions = MarshalConditions(in.Conditions)
	item.Actions = MarshalActions(in.Actions)
	item.Version++
	item.UpdatedBy = userID
	item.UpdatedAt = time.Now().UTC()
	if err := l.repo.SaveDefinition(l.ctx, tx, *item); err != nil {
		return model.WorkflowDefinitionModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not update workflow", http.StatusInternalServerError, err)
	}
	return *item, nil
}

func (l *WorkflowLogic) Archive(id uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	affected, err := l.repo.ArchiveDefinition(l.ctx, tx, id, time.Now().UTC())
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not archive workflow", http.StatusInternalServerError, err)
	}
	if affected == 0 {
		return apperrors.New(apperrors.CodeWorkflowNotFound, "workflow not found", http.StatusNotFound)
	}
	return nil
}

// FindForTest 保持旧 Test 端点的顺序：先加载工作流，任何查询失败都按 404 处理。
func (l *WorkflowLogic) FindForTest(id uuid.UUID) (model.WorkflowDefinitionModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	item, err := l.repo.FindDefinition(l.ctx, tx, id)
	if err != nil || item == nil {
		return model.WorkflowDefinitionModel{}, apperrors.Wrap(apperrors.CodeWorkflowNotFound, "workflow not found", http.StatusNotFound, err)
	}
	return *item, nil
}

// EvaluateTest 对已加载的工作流定义求值，不再重复查询。
func (l *WorkflowLogic) EvaluateTest(item model.WorkflowDefinitionModel, contextMap map[string]any) contract.WorkflowTestResult {
	conds, _ := UnmarshalConditions(item.Conditions)
	matched, why := EvaluateConditions(conds, contextMap)
	actions, _ := UnmarshalActions(item.Actions)
	out := contract.WorkflowTestResult{Matched: matched, Reason: why, WouldExecute: []string{}}
	if matched {
		out.WouldExecute = make([]string, 0, len(actions))
		for _, a := range actions {
			out.WouldExecute = append(out.WouldExecute, a.Type)
		}
	}
	return out
}

// Test 保留一次性调用入口，供不需要拆分请求解析顺序的场景使用。
func (l *WorkflowLogic) Test(ctx context.Context, tx *gorm.DB, id uuid.UUID, contextMap map[string]any) (contract.WorkflowTestResult, error) {
	item, err := l.FindForTest(id)
	if err != nil {
		return contract.WorkflowTestResult{}, err
	}
	return l.EvaluateTest(item, contextMap), nil
}

func (l *WorkflowLogic) Runs(id uuid.UUID, page int) ([]model.WorkflowRunModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	rows, err := l.repo.ListRuns(l.ctx, tx, id, 100, pagination.Offset(page, 100))
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list workflow runs", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *WorkflowLogic) RunDetail(id uuid.UUID) (model.WorkflowRunModel, []model.WorkflowRunStepModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	run, err := l.repo.FindRun(l.ctx, tx, id)
	if err != nil || run == nil {
		return model.WorkflowRunModel{}, nil, apperrors.Wrap(apperrors.CodeWorkflowRunNotFound, "workflow run not found", http.StatusNotFound, err)
	}
	steps, err := l.repo.ListSteps(l.ctx, tx, id)
	if err != nil {
		return model.WorkflowRunModel{}, nil, apperrors.Wrap(apperrors.CodeDatabase, "could not load workflow steps", http.StatusInternalServerError, err)
	}
	return *run, steps, nil
}

func (l *WorkflowLogic) RetryRun(id uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	run, err := l.repo.FindRunLocked(l.ctx, tx, id)
	if err != nil || run == nil {
		return apperrors.Wrap(apperrors.CodeWorkflowRunNotFound, "workflow run not found", http.StatusNotFound, err)
	}
	if run.Status != "failed" {
		return apperrors.New(apperrors.CodeRunNotRetryable, "only failed workflow runs can be retried", http.StatusConflict)
	}
	now := time.Now().UTC()
	if err := l.repo.UpdateRun(l.ctx, tx, run, map[string]any{
		"status": "queued", "attempts": 0, "last_error": nil, "available_at": now,
		"locked_at": nil, "started_at": nil, "completed_at": nil, "updated_at": now,
	}); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not queue workflow retry", http.StatusInternalServerError, err)
	}
	return nil
}

// EvaluateConditions 实现原有的条件求值，供 handler(Test) 与 worker 复用。
func EvaluateConditions(conditions []contract.WorkflowCondition, ctx map[string]any) (bool, string) {
	for i, c := range conditions {
		actual, ok := resolve(ctx, c.Field)
		if !ok {
			return false, "condition field is unavailable: " + c.Field
		}
		var expected any
		if err := json.Unmarshal(c.Value, &expected); err != nil {
			return false, "condition value is invalid"
		}
		if !compare(actual, expected, c.Operator) {
			return false, fmt.Sprintf("condition %d did not match", i+1)
		}
	}
	return true, "all conditions matched"
}

func resolve(root map[string]any, path string) (any, bool) {
	var current any = root
	for _, part := range strings.Split(path, ".") {
		m, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = m[part]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

func compare(a, b any, op string) bool {
	switch op {
	case "eq":
		return fmt.Sprint(a) == fmt.Sprint(b)
	case "neq":
		return fmt.Sprint(a) != fmt.Sprint(b)
	case "contains":
		if s, ok := a.(string); ok {
			return strings.Contains(strings.ToLower(s), strings.ToLower(fmt.Sprint(b)))
		}
		if arr, ok := a.([]any); ok {
			for _, v := range arr {
				if fmt.Sprint(v) == fmt.Sprint(b) {
					return true
				}
			}
		}
	case "in":
		if arr, ok := b.([]any); ok {
			for _, v := range arr {
				if fmt.Sprint(a) == fmt.Sprint(v) {
					return true
				}
			}
		}
	case "gt", "gte", "lt", "lte":
		x, xok := toFloat(a)
		y, yok := toFloat(b)
		if !xok || !yok {
			return false
		}
		switch op {
		case "gt":
			return x > y
		case "gte":
			return x >= y
		case "lt":
			return x < y
		case "lte":
			return x <= y
		}
	}
	return false
}

func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case string:
		n, e := strconv.ParseFloat(x, 64)
		return n, e == nil
	}
	return 0, false
}
