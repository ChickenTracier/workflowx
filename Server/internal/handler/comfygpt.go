package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"wf-server/internal/dto"
	"wf-server/internal/middleware"
	"wf-server/internal/service"
	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"github.com/gin-gonic/gin"
)

type ComfyGPTHandler struct{ service *service.ComfyGPTService }

func NewComfyGPTHandler(s *service.ComfyGPTService) *ComfyGPTHandler {
	return &ComfyGPTHandler{service: s}
}

func (h *ComfyGPTHandler) GetSettings(c *gin.Context) {
	settings, err := h.service.Settings()
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}
	app.Success(c, settings)
}

func (h *ComfyGPTHandler) SaveSettings(c *gin.Context) {
	var request dto.ComfyGPTSettingsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
		return
	}
	settings, err := h.service.SaveSettings(request)
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
		return
	}
	app.Success(c, settings)
}

func (h *ComfyGPTHandler) Status(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
	defer cancel()
	app.Success(c, h.service.Status(ctx))
}

func (h *ComfyGPTHandler) Chat(c *gin.Context) { h.chat(c, false) }
func (h *ComfyGPTHandler) Test(c *gin.Context) { h.chat(c, true) }

func (h *ComfyGPTHandler) chat(c *gin.Context, testing bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<20)
	var request dto.ComfyGPTRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
		return
	}
	if testing {
		request.DraftID = fmt.Sprintf("admin-test-%d", time.Now().UnixNano())
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Minute)
	defer cancel()
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("X-Accel-Buffering", "no")
	write := func(event string, data any) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		encoded, err := json.Marshal(data)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, encoded); err != nil {
			return err
		}
		c.Writer.Flush()
		return nil
	}
	if err := h.service.Chat(ctx, middleware.GetUserID(c), request, testing, write); err != nil {
		_ = write("error", map[string]string{"message": err.Error()})
	}
	_ = write("done", map[string]bool{"done": true})
}
