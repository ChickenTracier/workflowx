package handler

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"wf-server/internal/dto"
	"wf-server/internal/middleware"
	"wf-server/internal/repository"
	"wf-server/internal/service"
	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserHandler struct {
	userRepo      *repository.UserRepo
	workflowRepo  *repository.WorkflowRepo
	starRepo      *repository.StarRepo
	favRepo       *repository.CivitaiFavoriteRepo
	authService   *service.AuthService
	cacheService  *service.CacheService
	avatarDir     string
}

func NewUserHandler(
	userRepo *repository.UserRepo,
	workflowRepo *repository.WorkflowRepo,
	starRepo *repository.StarRepo,
	favRepo *repository.CivitaiFavoriteRepo,
	authService *service.AuthService,
	cacheService *service.CacheService,
	avatarDir string,
) *UserHandler {
	if avatarDir == "" {
		avatarDir = "./Avatars"
	}
	os.MkdirAll(avatarDir, 0755)
	return &UserHandler{
		userRepo: userRepo, workflowRepo: workflowRepo,
		starRepo: starRepo, favRepo: favRepo,
		authService: authService, cacheService: cacheService, avatarDir: avatarDir,
	}
}

func (h *UserHandler) GetProfile(c *gin.Context) {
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

	app.Success(c, dto.ToUserResponse(user))
}

func (h *UserHandler) GetUserWorkflows(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	isPublic := true
	params := repository.WorkflowListParams{
		Page:          page,
		PageSize:      pageSize,
		UserID:        uint(id),
		Sort:          "newest",
		IsPublic:      &isPublic,
		ExcludeHidden: true,
	}

	workflows, total, err := h.workflowRepo.List(params)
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

func (h *UserHandler) GetUserFavorites(c *gin.Context) {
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

	currentUserID := middleware.GetUserID(c)
	isOwner := currentUserID == uint(id)

	if user.PrivateFavorites && !isOwner {
		app.SuccessPage(c, []gin.H{}, 0, 1, 20)
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	starredWorkflows, total, err := h.starRepo.ListByUser(uint(id), page, pageSize)
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	ws := make([]dto.WorkflowResponse, len(starredWorkflows))
	for i, w := range starredWorkflows {
		ws[i] = dto.ToWorkflowResponse(&w, nil, false, false)
	}

	if h.cacheService != nil {
		modelFavs, _ := h.favRepo.ListByUser(uint(id))
		modelIDs := make([]int, len(modelFavs))
		for i, f := range modelFavs {
			modelIDs[i] = f.CivitaiModelID
		}
		if len(modelIDs) > 0 {
			models := h.cacheService.GetModelsByIDs(modelIDs)
			for _, m := range models {
				ws = append(ws, dto.WorkflowResponse{
					ID:          uint(m.ID),
					Title:       m.Name,
					Description: m.Description,
					CoverURL:    m.ImageURL,
					Category:    m.Type,
				})
			}
			total += int64(len(models))
		}
	}

	app.SuccessPage(c, ws, total, page, pageSize)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	user, err := h.userRepo.FindByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
			return
		}
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	username := c.PostForm("username")
	if username != "" && username != user.Username {
		existing, _ := h.userRepo.FindByUsername(username)
		if existing != nil && existing.ID != userID {
			app.Error(c, http.StatusConflict, errcode.ErrorConflict, "username already taken")
			return
		}
		user.Username = username
	}

	bio := c.PostForm("bio")
	user.Bio = bio

	file, err := c.FormFile("avatar")
	if err == nil {
		ext := filepath.Ext(file.Filename)
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
			app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, "avatar must be jpg/png/webp")
			return
		}
		filename := fmt.Sprintf("%d_%s%s", userID, username, ext)
		fullPath := filepath.Join(h.avatarDir, filename)
		if err := c.SaveUploadedFile(file, fullPath); err != nil {
			app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal, "avatar save failed")
			return
		}

		if user.AvatarURL != "" {
			oldName := filepath.Base(user.AvatarURL)
			os.Remove(filepath.Join(h.avatarDir, oldName))
		}

		user.AvatarURL = "/avatars/" + filename
	}

	if err := h.userRepo.Update(user); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, dto.ToUserResponse(user))
}
