package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"wf-server/internal/dto"
	"wf-server/internal/middleware"
	"wf-server/internal/repository"
	"wf-server/internal/service"
	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"github.com/gin-gonic/gin"
)

type ComfyGPTHandler struct {
	service       *service.ComfyGPTService
	conversations *repository.ConversationRepo
}

func NewComfyGPTHandler(s *service.ComfyGPTService, conversations *repository.ConversationRepo) *ComfyGPTHandler {
	return &ComfyGPTHandler{service: s, conversations: conversations}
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

func (h *ComfyGPTHandler) ListConversations(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "30"))
	items, err := h.conversations.List(middleware.GetUserID(c), limit)
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}
	result := make([]dto.ConversationSummary, len(items))
	for i, item := range items {
		result[i] = dto.ConversationSummary{ID: item.ID, DraftID: item.DraftID, Title: item.Title, UpdatedAt: item.UpdatedAt, LastMessageAt: item.LastMessageAt}
	}
	app.Success(c, result)
}

func (h *ComfyGPTHandler) GetConversation(c *gin.Context) {
	userID := middleware.GetUserID(c)
	conversation, err := h.conversations.Get(c.Param("id"), userID)
	if err != nil {
		app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
		return
	}
	messages, err := h.conversations.Messages(conversation.ID)
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}
	detail := dto.ConversationDetail{ConversationSummary: dto.ConversationSummary{ID: conversation.ID, DraftID: conversation.DraftID, Title: conversation.Title, UpdatedAt: conversation.UpdatedAt, LastMessageAt: conversation.LastMessageAt}}
	detail.Messages = make([]dto.ConversationMessageResponse, len(messages))
	for i, message := range messages {
		detail.Messages[i] = dto.ConversationMessageResponse{ID: message.ID, Role: message.Role, Content: message.Content, Thinking: message.Thinking, ToolCalls: message.ToolCalls, ToolResult: message.ToolResult, Proposal: message.Proposal, Status: message.Status, Error: message.Error, CreatedAt: message.CreatedAt}
	}
	app.Success(c, detail)
}

func (h *ComfyGPTHandler) RenameConversation(c *gin.Context) {
	var request struct {
		Title string `json:"title" binding:"required,max=200"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}
	if err := h.conversations.Rename(c.Param("id"), middleware.GetUserID(c), request.Title); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}
	app.Success(c, nil)
}

func (h *ComfyGPTHandler) DeleteConversation(c *gin.Context) {
	if err := h.conversations.Delete(c.Param("id"), middleware.GetUserID(c)); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}
	app.Success(c, nil)
}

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
