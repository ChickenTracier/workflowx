package handler

import (
	"errors"
	"net/http"
	"strconv"

	"wf-server/internal/dto"
	"wf-server/internal/middleware"
	"wf-server/internal/model"
	"wf-server/internal/repository"
	"wf-server/internal/service"
	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type WorkflowHandler struct {
	workflowService *service.WorkflowService
}

func NewWorkflowHandler(workflowService *service.WorkflowService) *WorkflowHandler {
	return &WorkflowHandler{workflowService: workflowService}
}

// CreateWorkflow godoc
// @Summary      Create workflow
// @Description  Create a new ComfyUI workflow
// @Tags         workflows
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body dto.CreateWorkflowRequest true "Workflow data"
// @Success      200  {object} app.Response{data=dto.WorkflowResponse}
// @Failure      400  {object} app.Response
// @Failure      401  {object} app.Response
// @Router       /workflows [post]
func (h *WorkflowHandler) Create(c *gin.Context) {
	var req dto.CreateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	w, err := h.workflowService.Create(userID, req.Title, req.Description, req.WorkflowJSON,
		req.CoverURL, req.Category, req.Tags, req.IsPublic, req.ModelRefs)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCivitaiArtifact) {
			app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
			return
		}
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, dto.ToWorkflowResponse(w, nil, false, false))
}

// GetWorkflow godoc
// @Summary      Get workflow detail
// @Description  Get a workflow by ID with model refs
// @Tags         workflows
// @Produce      json
// @Param        id path int true "Workflow ID"
// @Success      200  {object} app.Response{data=dto.WorkflowResponse}
// @Failure      404  {object} app.Response
// @Router       /workflows/{id} [get]
func (h *WorkflowHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	w, refs, err := h.workflowService.GetByID(uint(id))
	if err != nil {
		if errors.Is(err, service.ErrWorkflowNotFound) {
			app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
			return
		}
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	if w.IsHidden {
		userID := middleware.GetUserID(c)
		if userID == 0 || userID != w.UserID {
			app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
			return
		}
	}

	var isLiked, isStarred bool
	if userID := middleware.GetUserID(c); userID > 0 {
		isLiked, _ = h.workflowService.IsLiked(userID, uint(id))
		isStarred, _ = h.workflowService.IsStarred(userID, uint(id))
	}

	h.workflowService.IncrViewCount(uint(id))

	app.Success(c, dto.ToWorkflowResponse(w, refs, isLiked, isStarred))
}

// UpdateWorkflow godoc
// @Summary      Update workflow
// @Description  Update a workflow (owner only)
// @Tags         workflows
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "Workflow ID"
// @Param        body body dto.UpdateWorkflowRequest true "Updated fields"
// @Success      200  {object} app.Response{data=dto.WorkflowResponse}
// @Failure      403  {object} app.Response
// @Failure      404  {object} app.Response
// @Router       /workflows/{id} [put]
func (h *WorkflowHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	var req dto.UpdateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
		return
	}

	userID := middleware.GetUserID(c)

	var title, description, workflowJSON, coverURL, category, tags *string
	if req.Title != "" {
		title = &req.Title
	}
	if req.Description != "" {
		description = &req.Description
	}
	if req.WorkflowJSON != "" {
		workflowJSON = &req.WorkflowJSON
	}
	if req.CoverURL != "" {
		coverURL = &req.CoverURL
	}
	if req.Category != "" {
		category = &req.Category
	}
	if req.Tags != "" {
		tags = &req.Tags
	}

	w, err := h.workflowService.Update(userID, uint(id), title, description, workflowJSON, coverURL, category, tags, req.IsPublic)
	if err != nil {
		if errors.Is(err, service.ErrWorkflowNotFound) || errors.Is(err, gorm.ErrRecordNotFound) {
			app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
			return
		}
		if errors.Is(err, service.ErrNotOwner) {
			app.Error(c, http.StatusForbidden, errcode.ErrorForbidden)
			return
		}
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	_, refs, _ := h.workflowService.GetByID(uint(id))
	app.Success(c, dto.ToWorkflowResponse(w, refs, false, false))
}

// DeleteWorkflow godoc
// @Summary      Delete workflow
// @Description  Delete a workflow (owner only)
// @Tags         workflows
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "Workflow ID"
// @Success      200  {object} app.Response
// @Failure      403  {object} app.Response
// @Failure      404  {object} app.Response
// @Router       /workflows/{id} [delete]
func (h *WorkflowHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	userID := middleware.GetUserID(c)
	if err := h.workflowService.Delete(userID, uint(id)); err != nil {
		if errors.Is(err, service.ErrWorkflowNotFound) {
			app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
			return
		}
		if errors.Is(err, service.ErrNotOwner) {
			app.Error(c, http.StatusForbidden, errcode.ErrorForbidden)
			return
		}
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, nil)
}

// ListWorkflows godoc
// @Summary      List workflows
// @Description  List public workflows with pagination, search and filters
// @Tags         workflows
// @Produce      json
// @Param        page      query int false "Page number" default(1)
// @Param        page_size query int false "Page size" default(20)
// @Param        category  query string false "Category filter"
// @Param        search    query string false "Search in title/description"
// @Param        sort      query string false "Sort by: newest, popular, liked" default(newest)
// @Success      200  {object} app.Response{data=app.PageData}
// @Router       /workflows [get]
func (h *WorkflowHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	category := c.Query("category")
	search := c.Query("search")
	sort := c.DefaultQuery("sort", "newest")

	isPublic := true

	params := repository.WorkflowListParams{
		Page:          page,
		PageSize:      pageSize,
		Category:      category,
		Search:        search,
		Sort:          sort,
		IsPublic:      &isPublic,
		ExcludeHidden: true,
	}

	workflows, total, err := h.workflowService.List(params)
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	ws := make([]dto.WorkflowResponse, len(workflows))
	for i, w := range workflows {
		ws[i] = dto.ToWorkflowResponse(&w, nil, false, false)
	}

	app.SuccessPage(c, ws, total, page, pageSize)
}

// LikeWorkflow godoc
// @Summary      Like a workflow
// @Tags         workflows
// @Security     BearerAuth
// @Param        id path int true "Workflow ID"
// @Success      200  {object} app.Response
// @Router       /workflows/{id}/like [post]
func (h *WorkflowHandler) Like(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}
	userID := middleware.GetUserID(c)
	if err := h.workflowService.Like(userID, uint(id)); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}
	app.Success(c, nil)
}

// UnlikeWorkflow godoc
// @Summary      Unlike a workflow
// @Tags         workflows
// @Security     BearerAuth
// @Param        id path int true "Workflow ID"
// @Success      200  {object} app.Response
// @Router       /workflows/{id}/like [delete]
func (h *WorkflowHandler) Unlike(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}
	userID := middleware.GetUserID(c)
	if err := h.workflowService.Unlike(userID, uint(id)); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}
	app.Success(c, nil)
}

// StarWorkflow godoc
// @Summary      Star a workflow
// @Tags         workflows
// @Security     BearerAuth
// @Param        id path int true "Workflow ID"
// @Success      200  {object} app.Response
// @Router       /workflows/{id}/star [post]
func (h *WorkflowHandler) Star(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}
	userID := middleware.GetUserID(c)
	if err := h.workflowService.Star(userID, uint(id)); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}
	app.Success(c, nil)
}

// UnstarWorkflow godoc
// @Summary      Unstar a workflow
// @Tags         workflows
// @Security     BearerAuth
// @Param        id path int true "Workflow ID"
// @Success      200  {object} app.Response
// @Router       /workflows/{id}/star [delete]
func (h *WorkflowHandler) Unstar(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}
	userID := middleware.GetUserID(c)
	if err := h.workflowService.Unstar(userID, uint(id)); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}
	app.Success(c, nil)
}

type CommentHandler struct {
	commentRepo  *repository.CommentRepo
	workflowRepo *repository.WorkflowRepo
}

func NewCommentHandler(commentRepo *repository.CommentRepo, workflowRepo *repository.WorkflowRepo) *CommentHandler {
	return &CommentHandler{commentRepo: commentRepo, workflowRepo: workflowRepo}
}

// CreateComment godoc
// @Summary      Add comment to workflow
// @Tags         comments
// @Security     BearerAuth
// @Param        id path int true "Workflow ID"
// @Param        body body dto.CreateCommentRequest true "Comment content"
// @Success      200  {object} app.Response{data=dto.CommentResponse}
// @Router       /workflows/{id}/comments [post]
func (h *CommentHandler) Create(c *gin.Context) {
	wID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	_, err = h.workflowRepo.FindByID(uint(wID))
	if err != nil {
		app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
		return
	}

	var req dto.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	comment := &model.Comment{
		WorkflowID: uint(wID),
		UserID:     userID,
		Content:    req.Content,
		ParentID:   req.ParentID,
	}

	if err := h.commentRepo.Create(comment); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	h.workflowRepo.IncrCommentCount(uint(wID), 1)

	app.Success(c, dto.ToCommentResponse(comment))
}

// ListComments godoc
// @Summary      List workflow comments
// @Tags         comments
// @Param        id path int true "Workflow ID"
// @Param        page query int false "Page" default(1)
// @Param        page_size query int false "Page size" default(20)
// @Success      200  {object} app.Response{data=app.PageData}
// @Router       /workflows/{id}/comments [get]
func (h *CommentHandler) List(c *gin.Context) {
	wID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	comments, total, err := h.commentRepo.ListByWorkflow(uint(wID), page, pageSize)
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.SuccessPage(c, dto.ToCommentResponses(comments), total, page, pageSize)
}

// DeleteComment godoc
// @Summary      Delete a comment
// @Tags         comments
// @Security     BearerAuth
// @Param        id path int true "Workflow ID"
// @Param        cid path int true "Comment ID"
// @Success      200  {object} app.Response
// @Router       /workflows/{id}/comments/{cid} [delete]
func (h *CommentHandler) Delete(c *gin.Context) {
	wID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}
	cID, err := strconv.ParseUint(c.Param("cid"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	comment, err := h.commentRepo.FindByID(uint(cID))
	if err != nil || comment.WorkflowID != uint(wID) {
		app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
		return
	}

	userID := middleware.GetUserID(c)
	if comment.UserID != userID {
		app.Error(c, http.StatusForbidden, errcode.ErrorForbidden)
		return
	}

	rows, err := h.commentRepo.Delete(uint(cID))
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	if rows > 0 {
		h.workflowRepo.IncrCommentCount(uint(wID), -1)
	}

	app.Success(c, nil)
}
