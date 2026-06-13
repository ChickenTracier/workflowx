package handler

import (
	"net/http"

	"wf-server/internal/dto"
	"wf-server/internal/service"
	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"github.com/gin-gonic/gin"
)

type CivitaiHandler struct {
	civitaiService *service.CivitaiService
}

func NewCivitaiHandler(civitaiService *service.CivitaiService) *CivitaiHandler {
	return &CivitaiHandler{civitaiService: civitaiService}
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
// @Router       /api/v1/models/search [get]
func (h *CivitaiHandler) SearchModels(c *gin.Context) {
	var req dto.ModelSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
		return
	}

	result, err := h.civitaiService.SearchModels(service.ModelSearchParams{
		Query: req.Query,
		Tag:   req.Tag,
		Type:  req.Type,
		Page:  req.Page,
		Limit: req.Limit,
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
// @Router       /api/v1/models/{id} [get]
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
// @Router       /api/v1/models/versions/{id} [get]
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

func parseID(c *gin.Context) (int, error) {
	id := c.Param("id")
	return parseInt(id)
}

func parseInt(s string) (int, error) {
	n := 0
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0, nil
		}
		n = n*10 + int(ch-'0')
	}
	return n, nil
}
