package handler

import (
	"net/http"
	"strconv"

	"wf-server/internal/dto"
	"wf-server/internal/repository"
	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"github.com/gin-gonic/gin"
)

type PublicSummaryHandler struct {
	modelSummaryRepo *repository.ModelSummaryRepo
}

func NewPublicSummaryHandler(modelSummaryRepo *repository.ModelSummaryRepo) *PublicSummaryHandler {
	return &PublicSummaryHandler{modelSummaryRepo: modelSummaryRepo}
}

func (h *PublicSummaryHandler) GetModelSummary(c *gin.Context) {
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
