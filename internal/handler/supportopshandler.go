// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// SupportOpsHandler 是 supportops 模块的 HTTP 层，负责请求解析与响应封装。
type SupportOpsHandler struct{}

// NewSupportOpsHandler 构造 supportops 模块的 SupportOpsHandler。
func NewSupportOpsHandler() *SupportOpsHandler { return &SupportOpsHandler{} }

// currentUserID 解析当前用户 ID，失败时直接写入统一错误响应。
func (h *SupportOpsHandler) currentUserID(c *gin.Context) (uuid.UUID, bool) {
	uid, ok := commonhttp.ContextUUID(c, tenant.ContextUserIDKey, apperrors.CodeInvalidIdentity, "user identity is invalid")
	if !ok {
		return uuid.Nil, false
	}
	return uid, true
}

func (h *SupportOpsHandler) idParam(c *gin.Context, key string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(key))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidId, "invalid "+key, http.StatusBadRequest, err))
		return uuid.Nil, false
	}
	return id, true
}

func (h *SupportOpsHandler) GetPresence(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	uid, ok := h.currentUserID(c)
	if !ok {
		return
	}
	out, err := l.GetPresence(uid)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newPresenceResponse(out))
}

func (h *SupportOpsHandler) UpdatePresence(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	uid, ok := h.currentUserID(c)
	if !ok {
		return
	}
	var req contract.PresenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "status is required", http.StatusBadRequest, err))
		return
	}
	out, err := l.UpdatePresence(uid, contract.SupportOpsPresenceUpdate{Status: req.Status, MaxConcurrent: req.MaxConcurrent})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newPresenceResponse(out))
}

func (h *SupportOpsHandler) ListAgents(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	rows, err := l.ListAgents()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newAgentResponses(rows))
}

func (h *SupportOpsHandler) ListTeams(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	rows, err := l.ListTeams()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newTeamResponses(rows))
}

func (h *SupportOpsHandler) CreateTeam(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	var req contract.TeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "team name is required", http.StatusBadRequest, err))
		return
	}
	out, err := l.CreateTeam(req.Name, req.Description)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newTeamCreatedResponse(out))
}

func (h *SupportOpsHandler) UpdateTeam(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	id, ok := h.idParam(c, "teamID")
	if !ok {
		return
	}
	var req contract.TeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "team name is required", http.StatusBadRequest, err))
		return
	}
	if err := l.UpdateTeam(id, req.Name, req.Description); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.TeamUpdatedResponse{ID: id, Name: strings.TrimSpace(req.Name), Description: req.Description})
}

func (h *SupportOpsHandler) DeleteTeam(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	id, ok := h.idParam(c, "teamID")
	if !ok {
		return
	}
	if err := l.DeleteTeam(id); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.SupportopsDeletedResponse{Deleted: true})
}

func (h *SupportOpsHandler) ListTeamMembers(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	teamID, ok := h.idParam(c, "teamID")
	if !ok {
		return
	}
	rows, err := l.ListTeamMembers(teamID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newTeamMemberResponses(rows))
}

func (h *SupportOpsHandler) AddTeamMember(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	teamID, ok := h.idParam(c, "teamID")
	if !ok {
		return
	}
	var req contract.MemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidUser, "user_id is required", http.StatusBadRequest, err))
		return
	}
	if err := l.AddTeamMember(teamID, contract.SupportOpsMemberInput{UserID: req.UserID}); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.TeamMemberResultResponse{TeamID: teamID, UserID: req.UserID})
}

func (h *SupportOpsHandler) RemoveTeamMember(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	teamID, ok := h.idParam(c, "teamID")
	if !ok {
		return
	}
	userID, ok := h.idParam(c, "userID")
	if !ok {
		return
	}
	removed, err := l.RemoveTeamMember(teamID, userID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.RemovedResponse{Removed: removed})
}

func (h *SupportOpsHandler) ListNotes(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	convID, ok := h.idParam(c, "conversationID")
	if !ok {
		return
	}
	rows, err := l.ListNotes(convID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newNoteResponses(rows))
}

func (h *SupportOpsHandler) CreateNote(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	uid, ok := h.currentUserID(c)
	if !ok {
		return
	}
	convID, ok := h.idParam(c, "conversationID")
	if !ok {
		return
	}
	var req contract.NoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidNote, "note body is required", http.StatusBadRequest, err))
		return
	}
	out, err := l.CreateNote(uid, convID, contract.SupportOpsNoteInput{Body: req.Body})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newNoteResponse(out))
}

func (h *SupportOpsHandler) ListQuickReplies(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	uid, ok := h.currentUserID(c)
	if !ok {
		return
	}
	rows, err := l.ListQuickReplies(uid)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newQuickReplyResponses(rows))
}

func (h *SupportOpsHandler) CreateQuickReply(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	uid, ok := h.currentUserID(c)
	if !ok {
		return
	}
	var req contract.QuickReplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "title and content are required", http.StatusBadRequest, err))
		return
	}
	out, err := l.CreateQuickReply(uid, contract.SupportOpsQuickReplyInput{Shortcut: req.Shortcut, Title: req.Title, Content: req.Content, Visibility: req.Visibility})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newQuickReplyCreatedResponse(out))
}

func (h *SupportOpsHandler) UpdateQuickReply(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	uid, ok := h.currentUserID(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "replyID")
	if !ok {
		return
	}
	var req contract.QuickReplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "title and content are required", http.StatusBadRequest, err))
		return
	}
	err := l.UpdateQuickReply(uid, id, contract.SupportOpsQuickReplyInput{Shortcut: req.Shortcut, Title: req.Title, Content: req.Content, Visibility: req.Visibility})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.QuickReplyUpdatedResponse{ID: id, Updated: true})
}

func (h *SupportOpsHandler) DeleteQuickReply(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	uid, ok := h.currentUserID(c)
	if !ok {
		return
	}
	id, ok := h.idParam(c, "replyID")
	if !ok {
		return
	}
	if err := l.DeleteQuickReply(uid, id); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.SupportopsArchivedResponse{Archived: true})
}

func (h *SupportOpsHandler) ListSLAPolicies(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	rows, err := l.ListSLAPolicies()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newSLAResponses(rows))
}

func (h *SupportOpsHandler) CreateSLAPolicy(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	var req contract.SlaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "name is required", http.StatusBadRequest, err))
		return
	}
	out, err := l.CreateSLA(contract.SupportOpsSLAInput{Name: req.Name, FirstResponseSeconds: req.FirstResponseSeconds, ResolutionSeconds: req.ResolutionSeconds, Enabled: req.Enabled, IsDefault: req.IsDefault})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newSLACreatedResponse(out))
}

func (h *SupportOpsHandler) UpdateSLAPolicy(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	id, ok := h.idParam(c, "policyID")
	if !ok {
		return
	}
	var req contract.SlaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "invalid SLA policy", http.StatusBadRequest, err))
		return
	}
	err := l.UpdateSLA(id, contract.SupportOpsSLAInput{Name: req.Name, FirstResponseSeconds: req.FirstResponseSeconds, ResolutionSeconds: req.ResolutionSeconds, Enabled: req.Enabled, IsDefault: req.IsDefault})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.SlaUpdatedResponse{ID: id, Updated: true})
}

func (h *SupportOpsHandler) DeleteSLAPolicy(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	id, ok := h.idParam(c, "policyID")
	if !ok {
		return
	}
	if err := l.DeleteSLA(id); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.SupportopsDeletedResponse{Deleted: true})
}

func (h *SupportOpsHandler) Overview(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	out, err := l.Overview()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, supportopsNewOverviewResponse(out))
}

func (h *SupportOpsHandler) ClaimConversation(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	actorID, ok := h.currentUserID(c)
	if !ok {
		return
	}
	convID, ok := h.idParam(c, "conversationID")
	if !ok {
		return
	}
	result, err := l.ClaimConversation(actorID, convID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newAssignmentResponse(result))
}

func (h *SupportOpsHandler) AutoAssign(c *gin.Context) {
	l := logic.NewSupportOpsLogic(c.Request.Context())

	actorID, ok := h.currentUserID(c)
	if !ok {
		return
	}
	convID, ok := h.idParam(c, "conversationID")
	if !ok {
		return
	}
	var req contract.AutoAssignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "invalid auto assignment request", http.StatusBadRequest, err))
		return
	}
	result, err := l.AutoAssign(actorID, convID, req.TeamID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newAssignmentResponse(result))
}

// supportopsUserIDKey 与 auth.ContextUserID 的取值保持一致，避免 handler 层引入旧业务包。
const supportopsUserIDKey = "auth_user_id"

func newPresenceResponse(view contract.SupportOpsPresence) contract.PresenceResponse {
	return contract.PresenceResponse{Status: view.Status, MaxConcurrent: view.MaxConcurrent, LastSeenAt: view.LastSeenAt}
}

func newAgentResponses(rows []contract.SupportOpsAgentRow) []contract.AgentResponse {
	out := make([]contract.AgentResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, contract.AgentResponse{
			ID: row.ID, Email: row.Email, DisplayName: row.DisplayName, Avatar: row.Avatar, Status: row.Status,
			Presence: row.SupportOpsPresence, MaxConcurrent: row.MaxConcurrent,
			ActiveConversations: row.ActiveConversations, ResolvedToday: row.ResolvedToday,
			AvgFirstResponseSeconds: row.AvgFirstResponseSeconds,
		})
	}
	return out
}

func newTeamResponses(rows []contract.SupportOpsTeamRow) []contract.TeamResponse {
	out := make([]contract.TeamResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, contract.TeamResponse{
			ID: row.ID, Name: row.Name, Description: row.Description,
			IsDefault: row.IsDefault, MemberCount: row.MemberCount, CreatedAt: row.CreatedAt,
		})
	}
	return out
}

func newTeamCreatedResponse(view contract.SupportOpsTeamCreated) contract.TeamCreatedResponse {
	return contract.TeamCreatedResponse{ID: view.ID, Name: view.Name, Description: view.Description, IsDefault: view.IsDefault, CreatedAt: view.CreatedAt}
}

func newTeamMemberResponses(rows []contract.SupportOpsTeamMemberRow) []contract.TeamMemberResponse {
	out := make([]contract.TeamMemberResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, contract.TeamMemberResponse{
			UserID: row.UserID, Email: row.Email, DisplayName: row.DisplayName, Avatar: row.Avatar,
			Presence: row.SupportOpsPresence, CreatedAt: row.CreatedAt,
		})
	}
	return out
}

func newNoteResponse(view contract.SupportOpsNoteCreated) contract.NoteResponse {
	return contract.NoteResponse{ID: view.ID, Body: view.Body, AuthorID: view.AuthorID, AuthorName: view.AuthorName, CreatedAt: view.CreatedAt}
}

func newNoteResponses(rows []contract.SupportOpsNoteRow) []contract.NoteResponse {
	out := make([]contract.NoteResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, contract.NoteResponse{
			ID: row.ID, Body: row.Body, AuthorID: row.AuthorID,
			AuthorName: row.AuthorName, CreatedAt: row.CreatedAt,
		})
	}
	return out
}

func newQuickReplyResponses(rows []contract.SupportOpsQuickReplyRow) []contract.QuickReplyResponse {
	out := make([]contract.QuickReplyResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, contract.QuickReplyResponse{
			ID: row.ID, Shortcut: row.Shortcut, Title: row.Title, Content: row.Content,
			Visibility: row.Visibility, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt,
		})
	}
	return out
}

func newQuickReplyCreatedResponse(view contract.SupportOpsQuickReplyCreated) contract.QuickReplyCreatedResponse {
	return contract.QuickReplyCreatedResponse{ID: view.ID, Shortcut: view.Shortcut, Title: view.Title, Content: view.Content, Visibility: view.Visibility}
}

func newSLAResponses(rows []contract.SupportOpsSLARow) []contract.SlaResponse {
	out := make([]contract.SlaResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, contract.SlaResponse{
			ID: row.ID, Name: row.Name, FirstResponseSeconds: row.FirstResponseSeconds,
			ResolutionSeconds: row.ResolutionSeconds, Enabled: row.Enabled,
			IsDefault: row.IsDefault, CreatedAt: row.CreatedAt,
		})
	}
	return out
}

func newSLACreatedResponse(view contract.SupportOpsSLACreated) contract.SlaCreatedResponse {
	return contract.SlaCreatedResponse{
		ID: view.ID, Name: view.Name, FirstResponseSeconds: view.FirstResponseSeconds,
		ResolutionSeconds: view.ResolutionSeconds, Enabled: view.Enabled, IsDefault: view.IsDefault,
	}
}

func supportopsNewOverviewResponse(view contract.SupportOpsOverview) contract.SupportopsOverviewResponse {
	return contract.SupportopsOverviewResponse{
		Open: view.Open, Pending: view.Pending, ResolvedToday: view.ResolvedToday,
		Unassigned: view.Unassigned, AvailableAgents: view.AvailableAgents,
		ActiveAgents: view.ActiveAgents, SLAAtRisk: view.SLAAtRisk,
		SLABreached: view.SLABreached, AvgFirstResponseSeconds: view.AvgFirstResponseSeconds,
	}
}

func newAssignmentResponse(view contract.SupportOpsAssignmentResult) contract.AssignmentResponse {
	return contract.AssignmentResponse{
		ConversationID: view.ConversationID, AgentID: view.AgentID,
		Unchanged: view.Unchanged, Claimed: view.Claimed,
		AutomaticallyAssigned: view.AutomaticallyAssigned,
	}
}
