package handler

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"wf-server/internal/dto"
	"wf-server/internal/middleware"
	"wf-server/internal/model"
	"wf-server/internal/repository"
	"wf-server/internal/service"
	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AdminHandler struct {
	userRepo         *repository.UserRepo
	workflowRepo     *repository.WorkflowRepo
	modelBlockRepo   *repository.ModelBlockRepo
	modelSummaryRepo *repository.ModelSummaryRepo
	civitaiService   *service.CivitaiService
	astrbotService   *service.AstrbotService
}

func NewAdminHandler(
	userRepo *repository.UserRepo,
	workflowRepo *repository.WorkflowRepo,
	modelBlockRepo *repository.ModelBlockRepo,
	modelSummaryRepo *repository.ModelSummaryRepo,
	civitaiService *service.CivitaiService,
	astrbotService *service.AstrbotService,
) *AdminHandler {
	return &AdminHandler{
		userRepo:         userRepo,
		workflowRepo:     workflowRepo,
		modelBlockRepo:   modelBlockRepo,
		modelSummaryRepo: modelSummaryRepo,
		civitaiService:   civitaiService,
		astrbotService:   astrbotService,
	}
}

func parsePageParams(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return page, pageSize
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	page, pageSize := parsePageParams(c)
	var bannedFilter *bool
	if b := c.Query("banned"); b != "" {
		v, err := strconv.ParseBool(b)
		if err == nil {
			bannedFilter = &v
		}
	}

	users, total, err := h.userRepo.List(repository.UserListParams{
		Page:     page,
		PageSize: pageSize,
		Search:   c.Query("search"),
		Banned:   bannedFilter,
	})
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	resp := make([]dto.AdminUserResponse, len(users))
	for i, u := range users {
		resp[i] = dto.ToAdminUserResponse(&u)
	}
	app.SuccessPage(c, resp, total, page, pageSize)
}

func (h *AdminHandler) GetUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	user, err := h.userRepo.FindByID(uint(id))
	if err != nil {
		app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
		return
	}

	app.Success(c, dto.ToAdminUserResponse(user))
}

func (h *AdminHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	if err := h.userRepo.Delete(uint(id)); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, nil)
}

func (h *AdminHandler) BanUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	var req dto.BanUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	user, err := h.userRepo.FindByID(uint(id))
	if err != nil {
		app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
		return
	}

	user.IsBanned = req.Banned
	now := time.Now()
	user.BannedAt = &now
	user.BannedReason = req.Reason

	if err := h.userRepo.Update(user); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, dto.ToAdminUserResponse(user))
}

func (h *AdminHandler) UpdateUsername(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	var req dto.UpdateUsernameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	existing, _ := h.userRepo.FindByUsername(req.Username)
	if existing != nil && existing.ID != uint(id) {
		app.Error(c, http.StatusConflict, errcode.ErrorConflict, "username already taken")
		return
	}

	user, err := h.userRepo.FindByID(uint(id))
	if err != nil {
		app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
		return
	}

	user.Username = req.Username
	if err := h.userRepo.Update(user); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, dto.ToAdminUserResponse(user))
}

func (h *AdminHandler) ResetPassword(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	user, err := h.userRepo.FindByID(uint(id))
	if err != nil {
		app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	user.PasswordHash = string(hashedPassword)
	if err := h.userRepo.Update(user); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, nil)
}

func (h *AdminHandler) ListWorkflows(c *gin.Context) {
	page, pageSize := parsePageParams(c)
	var hiddenFilter *bool
	if h := c.Query("hidden"); h != "" {
		v, err := strconv.ParseBool(h)
		if err == nil {
			hiddenFilter = &v
		}
	}

	workflows, total, err := h.workflowRepo.List(repository.WorkflowListParams{
		Page:     page,
		PageSize: pageSize,
		Search:   c.Query("search"),
		IsHidden: hiddenFilter,
		Sort:     "newest",
	})
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	resp := make([]dto.AdminWorkflowResponse, len(workflows))
	for i, w := range workflows {
		resp[i] = dto.ToAdminWorkflowResponse(&w)
	}
	app.SuccessPage(c, resp, total, page, pageSize)
}

func (h *AdminHandler) DeleteWorkflow(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	if err := h.workflowRepo.Delete(uint(id)); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, nil)
}

func (h *AdminHandler) HideWorkflow(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	var req dto.HideWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	w, err := h.workflowRepo.FindByID(uint(id))
	if err != nil {
		app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
		return
	}

	userID := middleware.GetUserID(c)
	w.IsHidden = req.Hidden
	now := time.Now()
	w.HiddenAt = &now
	w.HiddenBy = &userID
	w.HiddenReason = req.Reason

	if err := h.workflowRepo.Update(w); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, dto.ToAdminWorkflowResponse(w))
}

func (h *AdminHandler) ListBlockedModels(c *gin.Context) {
	page, pageSize := parsePageParams(c)
	blocks, total, err := h.modelBlockRepo.List(page, pageSize)
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	resp := make([]dto.AdminModelBlockResponse, len(blocks))
	for i, b := range blocks {
		resp[i] = dto.ToAdminModelBlockResponse(&b)
	}
	app.SuccessPage(c, resp, total, page, pageSize)
}

func (h *AdminHandler) BlockModel(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	var req dto.BlockModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	userID := middleware.GetUserID(c)
	block := &model.ModelBlock{
		CivitaiModelID: id,
		BlockedBy:      userID,
		Reason:         req.Reason,
	}

	detail, err := h.civitaiService.GetModel(int64(id))
	if err == nil && detail != nil {
		block.ModelName = detail.Name
		block.ModelType = detail.Type
	}

	if err := h.modelBlockRepo.Create(block); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal, err.Error())
		return
	}

	app.Success(c, dto.ToAdminModelBlockResponse(block))
}

func (h *AdminHandler) UnblockModel(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	if err := h.modelBlockRepo.DeleteByModelID(id); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, nil)
}

func (h *AdminHandler) GetModelSummary(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	summary, err := h.modelSummaryRepo.FindByModelID(id)
	if err != nil {
		app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
		return
	}

	app.Success(c, dto.ToAdminModelSummaryResponse(summary))
}

func (h *AdminHandler) SummarizeModel(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	var req dto.SummarizeModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	if h.astrbotService == nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal, "AstrBot not configured")
		return
	}

	userID := middleware.GetUserID(c)
	personaLabel := req.ConfigName
	if req.PersonaDescriptor != "" {
		personaLabel = req.PersonaDescriptor
	}
	summary := &model.ModelSummary{
		CivitaiModelID: id,
		Status:         "pending",
		PersonaID:      personaLabel,
		SummarizedBy:   userID,
		SummarizedAt:   time.Now(),
	}

	if err := h.modelSummaryRepo.Upsert(summary); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	go h.processSummary(summary.ID, id, req.ConfigID, req.ConfigName, req.PersonaDescriptor)

	app.Success(c, dto.ToAdminModelSummaryResponse(summary))
}

func (h *AdminHandler) processSummary(summaryID uint, modelID int, configID, configName, personaDescriptor string) {
	h.modelSummaryRepo.UpdateStatus(summaryID, "processing", "", "")

	detail, err := h.civitaiService.GetModel(int64(modelID))
	if err != nil {
		log.Printf("[admin] processSummary: get model error: %v", err)
		h.modelSummaryRepo.UpdateStatus(summaryID, "failed", "", "")
		return
	}

	username := h.astrbotService.Username()
	modelDesc := "Name: " + detail.Name + "\nType: " + detail.Type + "\nDescription: " + detail.Description

	var sessionID string
	if personaDescriptor != "" {
		rawBody, err := h.astrbotService.ChatRaw(username, "", "/new", configID, configName)
		if err != nil {
			log.Printf("[admin] /new error: %v", err)
		} else {
			sessionID = service.ParseSSESessionID(rawBody)
		}
		if sessionID != "" {
			h.astrbotService.Chat(username, sessionID, "persona "+personaDescriptor, configID, configName)
		}
	}

	zhMsg := modelDesc + "\n\n请用中文总结以上模型，以 Markdown 格式输出。"
	rawBody, errZh := h.astrbotService.ChatRaw(username, sessionID, zhMsg, configID, configName)
	var summaryZh, summaryEn string
	if errZh != nil {
		log.Printf("[admin] astrbot chat zh error: %v", errZh)
	} else {
		summaryZh = service.ParseSSEPlain(rawBody)
		if sessionID == "" {
			sessionID = service.ParseSSESessionID(rawBody)
		}
	}

	if summaryZh != "" && sessionID != "" {
		resultEn, errEn := h.astrbotService.Chat(username, sessionID, "Please translate the above summary into English. Output in the same Markdown format.", configID, configName)
		if errEn != nil {
			log.Printf("[admin] astrbot chat en error: %v", errEn)
		} else {
			summaryEn = resultEn
		}
	}

	if summaryZh == "" && summaryEn == "" {
		h.modelSummaryRepo.UpdateStatus(summaryID, "failed", "", "")
	} else {
		h.modelSummaryRepo.UpdateStatus(summaryID, "completed", summaryZh, summaryEn)
	}
}

func (h *AdminHandler) ListModelSummaries(c *gin.Context) {
	page, pageSize := parsePageParams(c)
	includeHidden := c.DefaultQuery("hidden", "false") == "true"
	summaries, total, err := h.modelSummaryRepo.List(page, pageSize, includeHidden)
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	resp := make([]dto.AdminModelSummaryResponse, len(summaries))
	for i, s := range summaries {
		resp[i] = dto.ToAdminModelSummaryResponse(&s)
	}
	app.SuccessPage(c, resp, total, page, pageSize)
}

func (h *AdminHandler) HideModelSummary(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	var req struct {
		Hidden bool `json:"hidden"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	if err := h.modelSummaryRepo.Hide(uint(id), req.Hidden); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}
	app.Success(c, nil)
}

func (h *AdminHandler) DeleteModelSummary(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	if err := h.modelSummaryRepo.DeleteByID(uint(id)); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}
	app.Success(c, nil)
}

func (h *AdminHandler) ListAstrbotConfigs(c *gin.Context) {
	if h.astrbotService == nil {
		app.Success(c, []any{})
		return
	}

	configs, err := h.astrbotService.ListConfigs()
	if err != nil {
		log.Printf("[admin] astrbot configs error: %v", err)
		app.Success(c, []any{})
		return
	}

	app.Success(c, configs)
}

func (h *AdminHandler) ListAstrbotPersonas(c *gin.Context) {
	if h.astrbotService == nil {
		app.Success(c, []any{})
		return
	}

	personas, err := h.astrbotService.ListPersonas()
	if err != nil {
		log.Printf("[admin] astrbot personas error: %v", err)
		app.Success(c, []any{})
		return
	}

	app.Success(c, personas)
}
