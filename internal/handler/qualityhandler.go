// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// QualityHandler 是 quality 模块的 HTTP 层，负责请求解析与响应封装。
type QualityHandler struct{}

// NewQualityHandler 构造 quality 模块的 QualityHandler。
func NewQualityHandler() *QualityHandler { return &QualityHandler{} }

func (h *QualityHandler) ListScorecards(c *gin.Context) {
	l := logic.NewQualityLogic(c.Request.Context())

	rows, err := l.ListScorecards()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rows)
}

func (h *QualityHandler) CreateScorecard(c *gin.Context) {
	l := logic.NewQualityLogic(c.Request.Context())

	uid, ok := commonhttp.CurrentUserID(c)
	if !ok {
		return
	}
	var in contract.ScorecardInput
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.WrapPublic(apperrors.CodeInvalidScorecard, "scorecard name and 1-20 criteria are required", http.StatusBadRequest, err))
		return
	}
	criteria := make([]contract.QualityCriterionInput, 0, len(in.Criteria))
	for _, v := range in.Criteria {
		criteria = append(criteria, contract.QualityCriterionInput{Name: v.Name, Description: v.Description, Weight: v.Weight, SortOrder: v.SortOrder})
	}
	result, err := l.CreateScorecard(uid, contract.QualityScorecardInput{Name: in.Name, Description: in.Description, Criteria: criteria})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newScorecardResultResponse(result))
}

func (h *QualityHandler) Dashboard(c *gin.Context) {
	l := logic.NewQualityLogic(c.Request.Context())

	view, err := l.Dashboard()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newDashboardResponse(view))
}

func (h *QualityHandler) ListReviews(c *gin.Context) {
	l := logic.NewQualityLogic(c.Request.Context())

	rows, err := l.ListReviews(c.Query("status"), c.Query("agent_id"))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rows)
}

func (h *QualityHandler) EvaluateConversation(c *gin.Context) {
	l := logic.NewQualityLogic(c.Request.Context())

	uid, ok := commonhttp.CurrentUserID(c)
	if !ok {
		return
	}
	conversationID, err := uuid.Parse(c.Param("conversationID"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.WrapPublic(apperrors.CodeInvalidConversationId, "conversationID must be a UUID", http.StatusBadRequest, err))
		return
	}
	result, err := l.EvaluateConversation(uid, conversationID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newReviewResultResponse(result))
}

func (h *QualityHandler) UpdateFlag(c *gin.Context) {
	l := logic.NewQualityLogic(c.Request.Context())

	id, err := uuid.Parse(c.Param("flagID"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.WrapPublic(apperrors.CodeInvalidFlagId, "flagID must be a UUID", http.StatusBadRequest, err))
		return
	}
	var in contract.FlagRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.WrapPublic(apperrors.CodeInvalidRequest, "status must be open, resolved or dismissed", http.StatusBadRequest, err))
		return
	}
	if err := l.UpdateFlag(id, contract.QualityFlagUpdate{Status: in.Status, ResolutionNote: in.ResolutionNote}); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.QualityUpdatedResponse{Updated: true})
}

func (h *QualityHandler) ReviewDetail(c *gin.Context) {
	l := logic.NewQualityLogic(c.Request.Context())

	id, err := uuid.Parse(c.Param("reviewID"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.WrapPublic(apperrors.CodeInvalidReviewId, "reviewID must be a UUID", http.StatusBadRequest, err))
		return
	}
	review, err := l.ReviewDetail(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, review)
}

func newScorecardResultResponse(view contract.QualityScorecardResult) contract.ScorecardResultResponse {
	return contract.ScorecardResultResponse{ID: view.ID, Name: view.Name}
}

func newDashboardResponse(view contract.QualityDashboard) contract.DashboardResponse {
	return contract.DashboardResponse{
		Total:     view.Total,
		Average:   view.Average,
		Low:       view.Low,
		OpenFlags: view.OpenFlags,
		Recent:    view.Recent,
	}
}

func newReviewResultResponse(view contract.QualityReviewResult) contract.ReviewResultResponse {
	var flags []contract.AssessmentFlagResponse
	if view.QualityAssessment.Flags != nil {
		flags = make([]contract.AssessmentFlagResponse, 0, len(view.QualityAssessment.Flags))
		for _, f := range view.QualityAssessment.Flags {
			flags = append(flags, contract.AssessmentFlagResponse{Category: f.Category, Severity: f.Severity, Evidence: f.Evidence, Recommendation: f.Recommendation})
		}
	}
	var criteria []contract.AssessmentCriterionResponse
	if view.QualityAssessment.Criteria != nil {
		criteria = make([]contract.AssessmentCriterionResponse, 0, len(view.QualityAssessment.Criteria))
		for _, v := range view.QualityAssessment.Criteria {
			criteria = append(criteria, contract.AssessmentCriterionResponse{Name: v.Name, Score: v.Score, Feedback: v.Feedback})
		}
	}
	return contract.ReviewResultResponse{
		ID:           view.ID,
		OverallScore: view.OverallScore,
		Summary:      view.QualityAssessment.Summary,
		Strengths:    view.QualityAssessment.Strengths,
		Improvements: view.QualityAssessment.Improvements,
		Flags:        flags,
		Criteria:     criteria,
	}
}
