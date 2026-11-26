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
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"gorm.io/gorm"
)

// SupportOpsLogic 实现 supportops 模块的业务逻辑。
type SupportOpsLogic struct {
	ctx  context.Context
	repo *repo.SupportOpsRepo
}

// NewSupportOpsLogic 构造每请求一份的 SupportOpsLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewSupportOpsLogic(ctx context.Context) *SupportOpsLogic {
	return &SupportOpsLogic{ctx: ctx, repo: repo.NewSupportOpsRepo()}
}

func supportopsDatabaseError(message string, err error) error {
	return apperrors.Wrap(apperrors.CodeDatabase, message, http.StatusInternalServerError, err)
}

func (l *SupportOpsLogic) GetPresence(userID uuid.UUID) (contract.SupportOpsPresence, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	out, err := l.repo.GetPresence(l.ctx, tx, tenantID, userID)
	if err != nil {
		return out, supportopsDatabaseError("could not load presence", err)
	}
	if out.Status == "" {
		out.Status = "away"
		out.MaxConcurrent = 5
	}
	return out, nil
}

func (l *SupportOpsLogic) UpdatePresence(userID uuid.UUID, in contract.SupportOpsPresenceUpdate) (contract.SupportOpsPresence, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if in.Status != "available" && in.Status != "busy" && in.Status != "away" && in.Status != "offline" {
		return contract.SupportOpsPresence{}, apperrors.New(apperrors.CodeInvalidStatus, "status must be available, busy, away or offline", http.StatusBadRequest)
	}
	if in.MaxConcurrent == 0 {
		in.MaxConcurrent = 5
	}
	if in.MaxConcurrent < 1 || in.MaxConcurrent > 100 {
		return contract.SupportOpsPresence{}, apperrors.New(apperrors.CodeInvalidMaxConcurrent, "max_concurrent must be between 1 and 100", http.StatusBadRequest)
	}
	now := time.Now().UTC()
	if err := l.repo.UpdatePresence(l.ctx, tx, tenantID, userID, in.Status, in.MaxConcurrent, now); err != nil {
		return contract.SupportOpsPresence{}, supportopsDatabaseError("could not update presence", err)
	}
	return contract.SupportOpsPresence{Status: in.Status, MaxConcurrent: in.MaxConcurrent, LastSeenAt: now}, nil
}

func (l *SupportOpsLogic) ListAgents() ([]contract.SupportOpsAgentRow, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.Agents(l.ctx, tx, tenantID)
	if err != nil {
		return nil, supportopsDatabaseError("could not list agents", err)
	}
	return rows, nil
}

func (l *SupportOpsLogic) ListTeams() ([]contract.SupportOpsTeamRow, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.Teams(l.ctx, tx, tenantID)
	if err != nil {
		return nil, supportopsDatabaseError("could not list teams", err)
	}
	return rows, nil
}

func validateTeamName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 120 {
		return apperrors.New(apperrors.CodeInvalidName, "team name must be 1-120 characters", http.StatusBadRequest)
	}
	return nil
}

func (l *SupportOpsLogic) CreateTeam(name, description string) (contract.SupportOpsTeamCreated, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if err := validateTeamName(name); err != nil {
		return contract.SupportOpsTeamCreated{}, err
	}
	out, err := l.repo.CreateTeam(l.ctx, tx, tenantID, strings.TrimSpace(name), strings.TrimSpace(description))
	if err != nil {
		return contract.SupportOpsTeamCreated{}, apperrors.Wrap(apperrors.CodeTeamExists, "team name may already exist", http.StatusConflict, err)
	}
	return out, nil
}

func (l *SupportOpsLogic) UpdateTeam(id uuid.UUID, name, description string) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if err := validateTeamName(name); err != nil {
		return err
	}
	rows, err := l.repo.UpdateTeam(l.ctx, tx, tenantID, id, strings.TrimSpace(name), strings.TrimSpace(description))
	if err != nil {
		return apperrors.Wrap(apperrors.CodeTeamUpdateFailed, "could not update team", http.StatusConflict, err)
	}
	if rows == 0 {
		return apperrors.New(apperrors.CodeTeamNotFound, "team not found or default team is immutable", http.StatusNotFound)
	}
	return nil
}

func (l *SupportOpsLogic) DeleteTeam(id uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	n, err := l.repo.ConversationCountForTeam(l.ctx, tx, tenantID, id)
	if err == nil && n > 0 {
		return apperrors.New(apperrors.CodeTeamInUse, "move conversations to another team before deleting", http.StatusConflict)
	}
	rows, err := l.repo.DeleteTeam(l.ctx, tx, tenantID, id)
	if err != nil {
		return supportopsDatabaseError("could not delete team", err)
	}
	if rows == 0 {
		return apperrors.New(apperrors.CodeTeamNotFound, "team not found or default team is immutable", http.StatusNotFound)
	}
	return nil
}

func (l *SupportOpsLogic) ListTeamMembers(teamID uuid.UUID) ([]contract.SupportOpsTeamMemberRow, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.TeamMembers(l.ctx, tx, tenantID, teamID)
	if err != nil {
		return nil, supportopsDatabaseError("could not list team members", err)
	}
	return rows, nil
}

func (l *SupportOpsLogic) AddTeamMember(teamID uuid.UUID, in contract.SupportOpsMemberInput) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if in.UserID == uuid.Nil {
		return apperrors.New(apperrors.CodeInvalidUser, "user_id is required", http.StatusBadRequest)
	}
	exists, err := l.repo.ActiveUserCount(l.ctx, tx, tenantID, in.UserID)
	if err != nil {
		return supportopsDatabaseError("could not add team member", err)
	}
	if exists == 0 {
		return apperrors.New(apperrors.CodeMemberNotFound, "active member not found", http.StatusNotFound)
	}
	if err := l.repo.AddTeamMember(l.ctx, tx, tenantID, teamID, in.UserID); err != nil {
		return supportopsDatabaseError("could not add team member", err)
	}
	teamCount, err := l.repo.TeamCount(l.ctx, tx, tenantID, teamID)
	if err != nil {
		return supportopsDatabaseError("could not add team member", err)
	}
	if teamCount == 0 {
		return apperrors.New(apperrors.CodeTeamNotFound, "team not found", http.StatusNotFound)
	}
	return nil
}

func (l *SupportOpsLogic) RemoveTeamMember(teamID, userID uuid.UUID) (bool, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.RemoveTeamMember(l.ctx, tx, tenantID, teamID, userID)
	if err != nil {
		return false, supportopsDatabaseError("could not remove team member", err)
	}
	return rows > 0, nil
}

func (l *SupportOpsLogic) ListNotes(conversationID uuid.UUID) ([]contract.SupportOpsNoteRow, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.ListNotes(l.ctx, tx, tenantID, conversationID)
	if err != nil {
		return nil, supportopsDatabaseError("could not list internal notes", err)
	}
	return rows, nil
}

func (l *SupportOpsLogic) CreateNote(userID, conversationID uuid.UUID, in contract.SupportOpsNoteInput) (contract.SupportOpsNoteCreated, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	body := strings.TrimSpace(in.Body)
	if body == "" || len(body) > 10000 {
		return contract.SupportOpsNoteCreated{}, apperrors.New(apperrors.CodeInvalidNote, "note must be 1-10000 characters", http.StatusBadRequest)
	}
	exists, err := l.repo.ConversationCount(l.ctx, tx, tenantID, conversationID)
	if err != nil {
		return contract.SupportOpsNoteCreated{}, supportopsDatabaseError("could not create internal note", err)
	}
	if exists == 0 {
		return contract.SupportOpsNoteCreated{}, apperrors.New(apperrors.CodeConversationNotFound, "conversation not found", http.StatusNotFound)
	}
	out, err := l.repo.CreateNote(l.ctx, tx, tenantID, conversationID, userID, body)
	if err != nil {
		return contract.SupportOpsNoteCreated{}, supportopsDatabaseError("could not create internal note", err)
	}
	return out, nil
}

func (l *SupportOpsLogic) ListQuickReplies(userID uuid.UUID) ([]contract.SupportOpsQuickReplyRow, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.QuickReplies(l.ctx, tx, tenantID, userID)
	if err != nil {
		return nil, supportopsDatabaseError("could not list quick replies", err)
	}
	return rows, nil
}

func normalizeQuickReply(in contract.SupportOpsQuickReplyInput) contract.SupportOpsQuickReplyInput {
	in.Shortcut = strings.TrimSpace(in.Shortcut)
	in.Title = strings.TrimSpace(in.Title)
	in.Content = strings.TrimSpace(in.Content)
	if in.Shortcut == "" {
		in.Shortcut = "/" + strings.ToLower(strings.ReplaceAll(in.Title, " ", "-"))
	}
	if in.Visibility == "" {
		in.Visibility = "team"
	}
	return in
}

func (l *SupportOpsLogic) CreateQuickReply(userID uuid.UUID, in contract.SupportOpsQuickReplyInput) (contract.SupportOpsQuickReplyCreated, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	in = normalizeQuickReply(in)
	if in.Title == "" || len(in.Title) > 160 || in.Content == "" || len(in.Content) > 10000 {
		return contract.SupportOpsQuickReplyCreated{}, apperrors.New(apperrors.CodeInvalidRequest, "title/content length is invalid", http.StatusBadRequest)
	}
	if len(in.Shortcut) > 64 {
		return contract.SupportOpsQuickReplyCreated{}, apperrors.New(apperrors.CodeInvalidShortcut, "shortcut must be at most 64 characters", http.StatusBadRequest)
	}
	if in.Visibility != "team" && in.Visibility != "private" {
		return contract.SupportOpsQuickReplyCreated{}, apperrors.New(apperrors.CodeInvalidVisibility, "visibility must be team or private", http.StatusBadRequest)
	}
	out, err := l.repo.CreateQuickReply(l.ctx, tx, tenantID, userID, in)
	if err != nil {
		return contract.SupportOpsQuickReplyCreated{}, apperrors.Wrap(apperrors.CodeQuickReplyExists, "shortcut already exists", http.StatusConflict, err)
	}
	return out, nil
}

func (l *SupportOpsLogic) UpdateQuickReply(userID, id uuid.UUID, in contract.SupportOpsQuickReplyInput) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	in.Title = strings.TrimSpace(in.Title)
	in.Content = strings.TrimSpace(in.Content)
	in.Shortcut = strings.TrimSpace(in.Shortcut)
	if in.Title == "" || in.Content == "" {
		return apperrors.New(apperrors.CodeInvalidRequest, "title and content are required", http.StatusBadRequest)
	}
	if in.Visibility == "" {
		in.Visibility = "team"
	}
	if in.Visibility != "team" && in.Visibility != "private" {
		return apperrors.New(apperrors.CodeInvalidVisibility, "invalid visibility", http.StatusBadRequest)
	}
	rows, err := l.repo.UpdateQuickReply(l.ctx, tx, tenantID, userID, id, in)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeQuickReplyUpdateFailed, "could not update quick reply", http.StatusConflict, err)
	}
	if rows == 0 {
		return apperrors.New(apperrors.CodeQuickReplyNotFound, "quick reply not found", http.StatusNotFound)
	}
	return nil
}

func (l *SupportOpsLogic) DeleteQuickReply(userID, id uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.ArchiveQuickReply(l.ctx, tx, tenantID, userID, id)
	if err != nil {
		return supportopsDatabaseError("could not archive quick reply", err)
	}
	if rows == 0 {
		return apperrors.New(apperrors.CodeQuickReplyNotFound, "quick reply not found or not owned by current user", http.StatusNotFound)
	}
	return nil
}

func (l *SupportOpsLogic) ListSLAPolicies() ([]contract.SupportOpsSLARow, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.SLAPolicies(l.ctx, tx, tenantID)
	if err != nil {
		return nil, supportopsDatabaseError("could not list SLA policies", err)
	}
	return rows, nil
}

func validateSLA(in contract.SupportOpsSLAInput) error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || in.FirstResponseSeconds < 60 || in.FirstResponseSeconds > 2592000 || in.ResolutionSeconds < 300 || in.ResolutionSeconds > 7776000 || (in.IsDefault && !in.Enabled) {
		return apperrors.New(apperrors.CodeInvalidSla, "SLA thresholds are outside allowed ranges; default policy must be enabled", http.StatusBadRequest)
	}
	return nil
}

func (l *SupportOpsLogic) CreateSLA(in contract.SupportOpsSLAInput) (contract.SupportOpsSLACreated, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if err := validateSLA(in); err != nil {
		return contract.SupportOpsSLACreated{}, err
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.IsDefault {
		if err := l.repo.ClearDefaultSLA(l.ctx, tx, tenantID); err != nil {
			return contract.SupportOpsSLACreated{}, supportopsDatabaseError("could not update default SLA", err)
		}
	}
	out, err := l.repo.CreateSLA(l.ctx, tx, tenantID, in)
	if err != nil {
		return contract.SupportOpsSLACreated{}, apperrors.Wrap(apperrors.CodeSlaCreateFailed, "could not create SLA policy", http.StatusConflict, err)
	}
	return out, nil
}

func (l *SupportOpsLogic) UpdateSLA(id uuid.UUID, in contract.SupportOpsSLAInput) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if err := validateSLA(in); err != nil {
		return err
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.IsDefault {
		if err := l.repo.ClearDefaultSLA(l.ctx, tx, tenantID); err != nil {
			return supportopsDatabaseError("could not update default SLA", err)
		}
	}
	rows, err := l.repo.UpdateSLA(l.ctx, tx, tenantID, id, in)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeSlaUpdateFailed, "could not update SLA policy", http.StatusConflict, err)
	}
	if rows == 0 {
		return apperrors.New(apperrors.CodeSlaNotFound, "SLA policy not found", http.StatusNotFound)
	}
	return nil
}

func (l *SupportOpsLogic) DeleteSLA(id uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.DeleteSLA(l.ctx, tx, tenantID, id)
	if err != nil {
		return supportopsDatabaseError("could not delete SLA policy", err)
	}
	if rows == 0 {
		return apperrors.New(apperrors.CodeSlaNotFound, "policy not found or default policy cannot be deleted", http.StatusNotFound)
	}
	return nil
}

func (l *SupportOpsLogic) Overview() (contract.SupportOpsOverview, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	out, err := l.repo.Overview(l.ctx, tx, tenantID)
	if err != nil {
		return contract.SupportOpsOverview{}, supportopsDatabaseError("could not calculate conversation metrics", err)
	}
	return out, nil
}

// conversationNotFound 复现旧 failDB：记录不存在映射为 404 NOT_FOUND，其余为 500 DATABASE_ERROR。
func conversationNotFound(message string, err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperrors.Wrap(apperrors.CodeNotFound, message, http.StatusNotFound, err)
	}
	return supportopsDatabaseError(message, err)
}

func (l *SupportOpsLogic) ClaimConversation(actorID, conversationID uuid.UUID) (contract.SupportOpsAssignmentResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	result := contract.SupportOpsAssignmentResult{ConversationID: conversationID, AgentID: actorID}
	conv, err := l.repo.LockConversation(l.ctx, tx, tenantID, conversationID)
	if err != nil {
		return result, conversationNotFound("conversation not found", err)
	}
	if conv.Status == "closed" {
		return result, apperrors.New(apperrors.CodeConversationClosed, "closed conversation cannot be claimed", http.StatusConflict)
	}
	if _, err := l.repo.LockActiveAgent(l.ctx, tx, tenantID, actorID); err != nil {
		return result, apperrors.Wrap(apperrors.CodeAgentNotActive, "only active members can claim conversations", http.StatusForbidden, err)
	}
	presence, err := l.repo.LockPresence(l.ctx, tx, tenantID, actorID)
	if err != nil {
		return result, apperrors.Wrap(apperrors.CodeAgentPresenceMissing, "initialize your agent presence before claiming conversations", http.StatusConflict, err)
	}
	if presence.Status != "available" {
		return result, apperrors.New(apperrors.CodeAgentNotAvailable, "set your presence to available before claiming conversations", http.StatusConflict)
	}
	active, err := l.repo.ActiveConversationCount(l.ctx, tx, tenantID, actorID)
	if err != nil {
		return result, supportopsDatabaseError("could not claim conversation", err)
	}
	if presence.MaxConcurrent < 1 {
		presence.MaxConcurrent = 5
	}
	if active >= int64(presence.MaxConcurrent) {
		return result, apperrors.New(apperrors.CodeAgentCapacityReached, "your active conversation capacity is full", http.StatusConflict)
	}
	if conv.AssignedUserID != nil && *conv.AssignedUserID == actorID {
		result.Unchanged = true
		return result, nil
	}
	now := time.Now().UTC()
	if conv.AssignedUserID != nil {
		if err := l.repo.CloseOpenAssignment(l.ctx, tx, tenantID, conversationID, now); err != nil {
			return result, supportopsDatabaseError("could not close previous assignment", err)
		}
	}
	if err := l.repo.InsertAssignment(l.ctx, tx, tenantID, conversationID, actorID, actorID, now); err != nil {
		return result, supportopsDatabaseError("could not claim conversation", err)
	}
	if err := l.repo.UpdateConversationAssignment(l.ctx, tx, tenantID, conversationID, actorID, nil, now); err != nil {
		return result, supportopsDatabaseError("could not update conversation", err)
	}
	payload, _ := json.Marshal(map[string]any{"to_agent_id": actorID, "claimed": true})
	if err := l.repo.InsertConversationEvent(l.ctx, tx, tenantID, conversationID, actorID, "conversation.claimed", payload); err != nil {
		return result, supportopsDatabaseError("could not record claim event", err)
	}
	outboxPayload, _ := json.Marshal(map[string]any{"conversation_id": conversationID, "to_agent_id": actorID, "claimed": true})
	if err := l.repo.InsertOutbox(l.ctx, tx, tenantID, conversationID, outboxPayload, now); err != nil {
		return result, apperrors.Wrap(apperrors.CodeOutboxWriteFailed, "could not queue workflow trigger", http.StatusInternalServerError, err)
	}
	result.Claimed = true
	return result, nil
}

func (l *SupportOpsLogic) AutoAssign(actorID, conversationID uuid.UUID, teamID *uuid.UUID) (contract.SupportOpsAssignmentResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	result := contract.SupportOpsAssignmentResult{ConversationID: conversationID}
	conv, err := l.repo.LockConversation(l.ctx, tx, tenantID, conversationID)
	if err != nil {
		return result, conversationNotFound("conversation not found", err)
	}
	if conv.Status == "closed" {
		return result, apperrors.New(apperrors.CodeConversationClosed, "closed conversation cannot be assigned", http.StatusConflict)
	}
	chosen, err := l.repo.SelectAutoAssignAgent(l.ctx, tx, tenantID, teamID)
	if err != nil {
		return result, supportopsDatabaseError("could not select an available agent", err)
	}
	if chosen == uuid.Nil {
		return result, apperrors.New(apperrors.CodeNoAvailableAgent, "no available agent has capacity", http.StatusConflict)
	}
	result.AgentID = chosen
	now := time.Now().UTC()
	if conv.AssignedUserID != nil {
		// 与历史行为一致：关闭旧分配的失败被忽略。
		_ = l.repo.CloseOpenAssignment(l.ctx, tx, tenantID, conversationID, now)
	}
	if err := l.repo.InsertAssignment(l.ctx, tx, tenantID, conversationID, chosen, actorID, now); err != nil {
		return result, supportopsDatabaseError("could not save assignment", err)
	}
	if err := l.repo.UpdateConversationAssignment(l.ctx, tx, tenantID, conversationID, chosen, teamID, now); err != nil {
		return result, supportopsDatabaseError("could not update conversation", err)
	}
	payload, _ := json.Marshal(map[string]any{"to_agent_id": chosen, "team_id": teamID, "automatic": true})
	if err := l.repo.InsertConversationEvent(l.ctx, tx, tenantID, conversationID, actorID, "conversation.auto_assigned", payload); err != nil {
		return result, supportopsDatabaseError("could not record assignment event", err)
	}
	outboxPayload, _ := json.Marshal(map[string]any{"conversation_id": conversationID, "to_agent_id": chosen, "team_id": teamID, "automatic": true})
	if err := l.repo.InsertOutbox(l.ctx, tx, tenantID, conversationID, outboxPayload, now); err != nil {
		return result, apperrors.Wrap(apperrors.CodeOutboxWriteFailed, "could not queue workflow trigger", http.StatusInternalServerError, err)
	}
	result.AutomaticallyAssigned = true
	return result, nil
}
