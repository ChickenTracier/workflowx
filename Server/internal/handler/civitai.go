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
	"github.com/golang-jwt/jwt/v5"
)

type CivitaiHandler struct {
	civitaiService *service.CivitaiService
	authService    *service.AuthService
	favoriteRepo   *repository.CivitaiFavoriteRepo
	modelBlockRepo *repository.ModelBlockRepo
}

func NewCivitaiHandler(civitaiService *service.CivitaiService, authService *service.AuthService, favoriteRepo *repository.CivitaiFavoriteRepo, modelBlockRepo *repository.ModelBlockRepo) *CivitaiHandler {
	return &CivitaiHandler{civitaiService: civitaiService, authService: authService, favoriteRepo: favoriteRepo, modelBlockRepo: modelBlockRepo}
}

// SearchModels godoc
// @Summary      Search Civitai models
// @Description  Proxy search to Civitai API
// @Tags         models
// @Produce      json
// @Param        query query string false "Search query"
// @Param        tag   query string false "Tag filter"
// @Param        type  query string false "Model type filter"
// @Param        page  query int false "Page" default(1)
// @Param        limit query int false "Results per page" default(20)
// @Success      200  {object} app.Response{data=service.CivitaiSearchResult}
// @Router       /models/search [get]
func (h *CivitaiHandler) filterBlockedModels(items []service.CivitaiModel) []service.CivitaiModel {
	if h.modelBlockRepo == nil || len(items) == 0 {
		return items
	}
	blockedIDs, err := h.modelBlockRepo.GetAllModelIDs()
	if err != nil {
		return items
	}
	blocked := make(map[int]bool, len(blockedIDs))
	for _, id := range blockedIDs {
		blocked[id] = true
	}
	filtered := make([]service.CivitaiModel, 0, len(items))
	for _, item := range items {
		if !blocked[item.ID] {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func (h *CivitaiHandler) SearchModels(c *gin.Context) {
	result, err := h.civitaiService.SearchModels(service.ModelSearchParams{
		Query:  c.Query("query"),
		Tag:    c.Query("tag"),
		Type:   c.Query("type"),
		Page:   queryInt(c, "page", 1),
		Limit:  queryInt(c, "limit", 20),
		Cursor: c.Query("cursor"),
	})
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal, err.Error())
		return
	}

	result.Items = h.filterBlockedModels(result.Items)
	app.Success(c, result)
}

// GetModel godoc
// @Summary      Get Civitai model detail
// @Description  Get model detail from Civitai API
// @Tags         models
// @Produce      json
// @Param        id path int true "Civitai model ID"
// @Success      200  {object} app.Response{data=service.CivitaiModel}
// @Router       /models/{id} [get]
func (h *CivitaiHandler) GetModel(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	model, err := h.civitaiService.GetModel(int64(id))
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal, err.Error())
		return
	}

	if h.modelBlockRepo != nil {
		if _, err := h.modelBlockRepo.FindByModelID(id); err == nil {
			app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
			return
		}
	}

	app.Success(c, model)
}

// GetModelVersion godoc
// @Summary      Get Civitai model version
// @Description  Get model version detail from Civitai API
// @Tags         models
// @Produce      json
// @Param        id path int true "Civitai version ID"
// @Success      200  {object} app.Response{data=service.CivitaiModelVersion}
// @Router       /models/versions/{id} [get]
func (h *CivitaiHandler) GetModelVersion(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	version, err := h.civitaiService.GetModelVersion(id)
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal, err.Error())
		return
	}

	app.Success(c, version)
}

// DownloadModel godoc
// @Summary      Get model download URL
// @Description  Requires auth via Bearer header or access_token query param. type=json returns download URL, type=redirect does a 302 redirect.
// @Tags         models
// @Produce      json
// @Param        id            path  int    true  "Civitai version ID"
// @Param        access_token  query string false "Access token (alternative to Bearer header)"
// @Param        type          query string false "Response type: json or redirect" default(json) Enums(json, redirect)
// @Success      200  {object} app.Response{data=service.DownloadURLResponse}
// @Success      302
// @Failure      401  {object} app.Response
// @Failure      500  {object} app.Response
// @Router       /models/download/{id} [get]
func (h *CivitaiHandler) DownloadModel(c *gin.Context) {
	if !h.checkAuth(c) {
		return
	}

	id, err := parseID(c)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	downloadURL, err := h.civitaiService.GetDownloadURL(int64(id), int64(queryInt(c, "fileId", 0)))
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal, err.Error())
		return
	}

	respType := c.DefaultQuery("type", "json")
	if respType == "redirect" {
		c.Redirect(http.StatusFound, downloadURL)
		return
	}

	app.Success(c, service.DownloadURLResponse{URL: downloadURL})
}

// DownloadManifest godoc
// @Summary      Resolve an exact Civitai artifact manifest
// @Description  Validates model/version/file ownership and immutable artifact metadata before resolving a signed URL.
// @Tags         models
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body dto.DownloadManifestRequest true "Exact Civitai artifact IDs"
// @Success      200 {object} app.Response{data=service.DownloadManifest}
// @Failure      400 {object} app.Response
// @Failure      401 {object} app.Response
// @Failure      502 {object} app.Response
// @Router       /models/download-manifest [post]
func (h *CivitaiHandler) DownloadManifest(c *gin.Context) {
	var req dto.DownloadManifestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}
	manifest, err := h.civitaiService.GetDownloadManifest(req.ModelID, req.VersionID, req.FileID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCivitaiArtifact) {
			app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
			return
		}
		app.Error(c, http.StatusBadGateway, errcode.ErrorInternal, err.Error())
		return
	}
	app.Success(c, manifest)
}

func (h *CivitaiHandler) checkAuth(c *gin.Context) bool {
	token := h.extractToken(c)
	if token == "" {
		app.Error(c, http.StatusUnauthorized, errcode.ErrorUnauthorized)
		return false
	}

	claims, err := h.authService.ParseToken(token)
	if err != nil {
		code := errcode.ErrorTokenInvalid
		if errors.Is(err, jwt.ErrTokenExpired) {
			code = errcode.ErrorTokenExpired
		}
		app.Error(c, http.StatusUnauthorized, code)
		return false
	}

	c.Set("user_id", claims.UserID)
	c.Set("username", claims.Username)
	return true
}

func (h *CivitaiHandler) extractToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			return authHeader[7:]
		}
		return authHeader
	}

	if token := c.Query("access_token"); token != "" {
		return token
	}

	return ""
}

func parseID(c *gin.Context) (int, error) {
	return strconv.Atoi(c.Param("id"))
}

func queryInt(c *gin.Context, key string, def int) int {
	n, err := strconv.Atoi(c.Query(key))
	if err != nil || n <= 0 {
		return def
	}
	return n
}

// StarModel godoc
// @Summary      Star a Civitai model
// @Tags         models
// @Security     BearerAuth
// @Param        id path int true "Civitai model ID"
// @Success      200  {object} app.Response
// @Router       /models/{id}/star [post]
func (h *CivitaiHandler) StarModel(c *gin.Context) {
	if !h.checkAuth(c) {
		return
	}

	id, err := parseID(c)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	userID := middleware.GetUserID(c)
	fav := &model.CivitaiFavorite{
		UserID:         userID,
		CivitaiModelID: id,
	}
	if err := h.favoriteRepo.Create(fav); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}
	app.Success(c, nil)
}

// UnstarModel godoc
// @Summary      Unstar a Civitai model
// @Tags         models
// @Security     BearerAuth
// @Param        id path int true "Civitai model ID"
// @Success      200  {object} app.Response
// @Router       /models/{id}/star [delete]
func (h *CivitaiHandler) UnstarModel(c *gin.Context) {
	if !h.checkAuth(c) {
		return
	}

	id, err := parseID(c)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	userID := middleware.GetUserID(c)
	if err := h.favoriteRepo.Delete(userID, id); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}
	app.Success(c, nil)
}

// IsModelStarred godoc
// @Summary      Check if model is starred
// @Tags         models
// @Security     BearerAuth
// @Param        id path int true "Civitai model ID"
// @Success      200  {object} app.Response
// @Router       /models/{id}/starred [get]
func (h *CivitaiHandler) IsModelStarred(c *gin.Context) {
	if !h.checkAuth(c) {
		return
	}

	id, err := parseID(c)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	userID := middleware.GetUserID(c)
	starred, err := h.favoriteRepo.Exists(userID, id)
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}
	app.Success(c, gin.H{"starred": starred})
}
