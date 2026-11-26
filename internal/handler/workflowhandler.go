// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
	"github.com/hayobert/omnidesk-ai/internal/model"
)

// WorkflowHandler 是 workflow 模块的 HTTP 层，负责请求解析与响应封装。
type WorkflowHandler struct{}

// NewWorkflowHandler 构造 workflow 模块的 WorkflowHandler。
func NewWorkflowHandler() *WorkflowHandler { return &WorkflowHandler{} }

// currentUserID 解析当前用户 ID，失败时直接写入统一错误响应。
func (h *WorkflowHandler) currentUserID(c *gin.Context) (uuid.UUID, bool) {
	uid, ok := commonhttp.ContextUUID(c, tenant.ContextUserIDKey, apperrors.CodeInvalidIdentity, "user identity is invalid")
	if !ok {
		return uuid.Nil, false
	}
	return uid, true
}

func (h *WorkflowHandler) workflowID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("workflowID"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidWorkflowId, "workflowID must be a UUID", http.StatusBadRequest))
		return uuid.Nil, false
	}
	return id, true
}

func (h *WorkflowHandler) runID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("runID"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRunId, "runID must be a UUID", http.StatusBadRequest))
		return uuid.Nil, false
	}
	return id, true
}

func (h *WorkflowHandler) List(c *gin.Context) {
	l := logic.NewWorkflowLogic(c.Request.Context())

	rows, err := l.List()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rows)
}

func (h *WorkflowHandler) Create(c *gin.Context) {
	l := logic.NewWorkflowLogic(c.Request.Context())

	uid, ok := h.currentUserID(c)
	if !ok {
		return
	}
	var in contract.DefinitionRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "invalid workflow definition", http.StatusBadRequest))
		return
	}
	item, err := l.Create(uid, toDefinitionInput(in))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, item)
}

func (h *WorkflowHandler) Get(c *gin.Context) {
	l := logic.NewWorkflowLogic(c.Request.Context())

	id, ok := h.workflowID(c)
	if !ok {
		return
	}
	item, err := l.Get(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, item)
}

func (h *WorkflowHandler) Update(c *gin.Context) {
	l := logic.NewWorkflowLogic(c.Request.Context())

	uid, ok := h.currentUserID(c)
	if !ok {
		return
	}
	id, ok := h.workflowID(c)
	if !ok {
		return
	}
	var in contract.DefinitionRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "invalid workflow definition", http.StatusBadRequest))
		return
	}
	item, err := l.Update(id, uid, toDefinitionInput(in))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, item)
}

func (h *WorkflowHandler) Archive(c *gin.Context) {
	l := logic.NewWorkflowLogic(c.Request.Context())

	id, ok := h.workflowID(c)
	if !ok {
		return
	}
	if err := l.Archive(id); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newArchiveResponse(id))
}

func (h *WorkflowHandler) Test(c *gin.Context) {
	l := logic.NewWorkflowLogic(c.Request.Context())

	id, ok := h.workflowID(c)
	if !ok {
		return
	}
	item, err := l.FindForTest(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	var req contract.TestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "context must be a JSON object", http.StatusBadRequest))
		return
	}
	commonhttp.OK(c, http.StatusOK, newTestResponse(l.EvaluateTest(item, req.Context)))
}

func (h *WorkflowHandler) Runs(c *gin.Context) {
	l := logic.NewWorkflowLogic(c.Request.Context())

	id, ok := h.workflowID(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	if page > 100000 {
		page = 100000
	}
	rows, err := l.Runs(id, page)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rows)
}

func (h *WorkflowHandler) RunDetail(c *gin.Context) {
	l := logic.NewWorkflowLogic(c.Request.Context())

	id, ok := h.runID(c)
	if !ok {
		return
	}
	run, steps, err := l.RunDetail(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newRunDetailResponse(run, steps))
}

func (h *WorkflowHandler) RetryRun(c *gin.Context) {
	l := logic.NewWorkflowLogic(c.Request.Context())

	id, ok := h.runID(c)
	if !ok {
		return
	}
	if err := l.RetryRun(id); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, workflowNewRetryResponse(id))
}

func toDefinitionInput(in contract.DefinitionRequest) contract.WorkflowDefinitionInput {
	out := contract.WorkflowDefinitionInput{
		Name: in.Name, Description: in.Description, Status: in.Status, TriggerType: in.TriggerType,
		Conditions: make([]contract.WorkflowCondition, 0, len(in.Conditions)),
		Actions:    make([]contract.WorkflowAction, 0, len(in.Actions)),
	}
	for _, c := range in.Conditions {
		out.Conditions = append(out.Conditions, contract.WorkflowCondition{Field: c.Field, Operator: c.Operator, Value: c.Value})
	}
	for _, a := range in.Actions {
		out.Actions = append(out.Actions, contract.WorkflowAction{Type: a.Type, Config: a.Config})
	}
	return out
}

// ---- merged from go ----

func newArchiveResponse(id uuid.UUID) gin.H {
	return gin.H{"id": id, "status": "archived"}
}

func newTestResponse(r contract.WorkflowTestResult) gin.H {
	return gin.H{"matched": r.Matched, "reason": r.Reason, "would_execute": r.WouldExecute}
}

func newRunDetailResponse(run model.WorkflowRunModel, steps []model.WorkflowRunStepModel) gin.H {
	return gin.H{"run": run, "steps": steps}
}

func workflowNewRetryResponse(id uuid.UUID) gin.H {
	return gin.H{"id": id, "status": "queued"}
}
