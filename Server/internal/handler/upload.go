package handler

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"wf-server/internal/config"
	"wf-server/internal/middleware"
	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"github.com/gin-gonic/gin"
)

type UploadHandler struct {
	cfg config.UploadConfig
}

func NewUploadHandler(cfg config.UploadConfig) *UploadHandler {
	return &UploadHandler{cfg: cfg}
}

func (h *UploadHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, "no file provided")
		return
	}

	if file.Size > h.cfg.MaxSize {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, fmt.Sprintf("file too large, max %d bytes", h.cfg.MaxSize))
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowed := false
	for _, ae := range h.cfg.AllowedExts {
		if ext == ae {
			allowed = true
			break
		}
	}
	if !allowed {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid,
			fmt.Sprintf("file type %s not allowed, allowed: %s", ext, strings.Join(h.cfg.AllowedExts, ", ")))
		return
	}

	userID := middleware.GetUserID(c)
	filename := fmt.Sprintf("%d_%d%s", userID, time.Now().UnixNano(), ext)
	fullPath := filepath.Join(h.cfg.Dir, filename)

	if err := c.SaveUploadedFile(file, fullPath); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal, "save file failed")
		return
	}

	app.Success(c, gin.H{
		"filename": filename,
		"url":      fmt.Sprintf("/uploads/%s", filename),
		"size":     file.Size,
	})
}
