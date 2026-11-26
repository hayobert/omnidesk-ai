// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/repo"
)

// QualityLogic 实现 quality 模块的业务逻辑。
type QualityLogic struct {
	ctx  context.Context
	repo *repo.QualityRepo
	ai   *AILogic
}

// NewQualityLogic 构造每请求一份的 QualityLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewQualityLogic(ctx context.Context) *QualityLogic {
	return &QualityLogic{ctx: ctx, repo: repo.NewQualityRepo(), ai: NewAILogic(ctx)}
}

func (l *QualityLogic) ListScorecards() ([]map[string]any, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	rows, err := l.repo.ListScorecards(l.ctx, tx)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list scorecards", http.StatusInternalServerError, err)
	}
	for i := range rows {
		criteria, _ := l.repo.ScorecardCriteria(l.ctx, tx, rows[i]["id"])
		rows[i]["criteria"] = criteria
	}
	return rows, nil
}

func (l *QualityLogic) CreateScorecard(userID uuid.UUID, in contract.QualityScorecardInput) (contract.QualityScorecardResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	result := contract.QualityScorecardResult{Name: in.Name}
	if strings.TrimSpace(in.Name) == "" || len(in.Name) > 120 || len(in.Criteria) == 0 || len(in.Criteria) > 20 {
		return result, apperrors.New(apperrors.CodeInvalidScorecard, "scorecard name and 1-20 criteria are required", http.StatusBadRequest)
	}
	total := 0
	criteria := make([]contract.QualityCriterionInput, 0, len(in.Criteria))
	for _, v := range in.Criteria {
		if strings.TrimSpace(v.Name) == "" || len(v.Name) > 100 || v.Weight < 1 || v.Weight > 100 {
			return result, apperrors.New(apperrors.CodeInvalidCriterion, "criterion name and weight 1-100 are required", http.StatusBadRequest)
		}
		total += v.Weight
		v.Name = strings.TrimSpace(v.Name)
		criteria = append(criteria, v)
	}
	if total != 100 {
		return result, apperrors.New(apperrors.CodeInvalidWeights, "criterion weights must total 100", http.StatusBadRequest)
	}
	id := uuid.New()
	err := l.repo.CreateScorecard(l.ctx, tx, id, tenantID, userID, strings.TrimSpace(in.Name), in.Description, criteria)
	if err != nil {
		return result, apperrors.Wrap(apperrors.CodeDatabase, "could not create scorecard", http.StatusInternalServerError, err)
	}
	result.ID = id
	return result, nil
}

func (l *QualityLogic) Dashboard() (contract.QualityDashboard, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	total, err := l.repo.DashboardTotal(l.ctx, tx)
	if err != nil {
		return contract.QualityDashboard{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load quality dashboard", http.StatusInternalServerError, err)
	}
	return contract.QualityDashboard{
		Total:     total,
		Average:   l.repo.DashboardAverage(l.ctx, tx),
		Low:       l.repo.DashboardLow(l.ctx, tx),
		OpenFlags: l.repo.DashboardOpenFlags(l.ctx, tx),
		Recent:    l.repo.DashboardRecent(l.ctx, tx),
	}, nil
}

func (l *QualityLogic) ListReviews(status, agent string) ([]map[string]any, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	rows, err := l.repo.ListReviews(l.ctx, tx, status, agent)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list reviews", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *QualityLogic) EvaluateConversation(userID, conversationID uuid.UUID) (contract.QualityReviewResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	conv, err := l.repo.ConversationByID(l.ctx, tx, tenantID, conversationID)
	if err != nil {
		return contract.QualityReviewResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load conversation", http.StatusInternalServerError, err)
	}
	if conv == nil {
		return contract.QualityReviewResult{}, apperrors.New(apperrors.CodeConversationNotFound, "conversation not found", http.StatusNotFound)
	}
	messages, err := l.repo.Transcript(l.ctx, tx, tenantID, conversationID)
	if err != nil {
		return contract.QualityReviewResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load conversation transcript", http.StatusInternalServerError, err)
	}
	if len(messages) < 2 {
		return contract.QualityReviewResult{}, apperrors.New(apperrors.CodeInsufficientTranscript, "at least two messages are required for quality evaluation", http.StatusConflict)
	}
	var b strings.Builder
	for _, m := range messages {
		if m.Content == nil || strings.TrimSpace(*m.Content) == "" {
			continue
		}
		role := "客户"
		if m.SenderType == "agent" || m.SenderType == "ai" {
			role = "客服"
		}
		b.WriteString(role)
		b.WriteString("：")
		b.WriteString(*m.Content)
		b.WriteString("\n")
	}
	evalCtx, cancel := context.WithTimeout(l.ctx, 90*time.Second)
	defer cancel()
	raw, err := l.ai.EvaluateQualityTranscript(evalCtx, tx, tenantID, b.String())
	if err != nil {
		return contract.QualityReviewResult{}, apperrors.New(apperrors.CodeQualityAiUnavailable, "quality AI assessment failed; verify the tenant default chat model configuration", http.StatusServiceUnavailable)
	}
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)
	var assessment contract.QualityAssessment
	if err := json.Unmarshal([]byte(raw), &assessment); err != nil || assessment.OverallScore < 0 || assessment.OverallScore > 100 {
		return contract.QualityReviewResult{}, apperrors.New(apperrors.CodeInvalidAiAssessment, "AI returned an invalid quality assessment", http.StatusBadGateway)
	}
	if len(assessment.Summary) > 4000 {
		assessment.Summary = assessment.Summary[:4000]
	}
	reviewID := uuid.New()
	var agentID *uuid.UUID
	if conv.AssignedUserID != nil {
		agentID = conv.AssignedUserID
	}
	if err := l.repo.SaveReview(l.ctx, tx, reviewID, tenantID, conversationID, agentID, &userID, assessment, time.Now().UTC()); err != nil {
		return contract.QualityReviewResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not save quality review", http.StatusInternalServerError, err)
	}
	return contract.QualityReviewResult{ID: reviewID, OverallScore: assessment.OverallScore, QualityAssessment: assessment}, nil
}

func (l *QualityLogic) UpdateFlag(id uuid.UUID, in contract.QualityFlagUpdate) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	if !validValue(in.Status, "open", "resolved", "dismissed") {
		return apperrors.New(apperrors.CodeInvalidStatus, "status must be open, resolved or dismissed", http.StatusBadRequest)
	}
	rows, err := l.repo.UpdateFlag(l.ctx, tx, id, in.Status, in.ResolutionNote, time.Now().UTC())
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not update quality flag", http.StatusInternalServerError, err)
	}
	if rows == 0 {
		return apperrors.New(apperrors.CodeFlagNotFound, "flag not found", http.StatusNotFound)
	}
	return nil
}

func validValue(value string, allowed ...string) bool {
	for _, item := range allowed {
		if value == item {
			return true
		}
	}
	return false
}

func (l *QualityLogic) ReviewDetail(id uuid.UUID) (map[string]any, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	review, err := l.repo.ReviewByID(l.ctx, tx, id)
	if err != nil || review == nil {
		return nil, apperrors.Wrap(apperrors.CodeReviewNotFound, "review not found", http.StatusNotFound, err)
	}
	review["flags"] = l.repo.ReviewFlags(l.ctx, tx, id)
	review["criteria"] = l.repo.ReviewCriteria(l.ctx, tx, id)
	return review, nil
}
