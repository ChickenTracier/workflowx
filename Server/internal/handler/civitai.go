package handler

import (
	"net/http"
	"strconv"

	"wf-server/internal/service"
	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"github.com/gin-gonic/gin"
)

type CivitaiHandler struct {
	civitaiService *service.CivitaiService
	authService    *service.AuthService
}

func NewCivitaiHandler(civitaiService *service.CivitaiService, authService *service.AuthService) *CivitaiHandler {
	return &CivitaiHandler{civitaiService: civitaiService, authService: authService}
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

	model, err := h.civitaiService.GetModel(id)
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal, err.Error())
		return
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
	id, err := parseID(c)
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

	downloadURL, err := h.civitaiService.GetDownloadURL(id)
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

func (h *CivitaiHandler) checkAuth(c *gin.Context) bool {
	token := h.extractToken(c)
	if token == "" {
		app.Error(c, http.StatusUnauthorized, errcode.ErrorUnauthorized)
		return false
	}

	claims, err := h.authService.ParseToken(token)
	if err != nil {
		app.Error(c, http.StatusUnauthorized, errcode.ErrorTokenExpired)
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
