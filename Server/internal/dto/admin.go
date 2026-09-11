package dto

import (
	"time"
	"wf-server/internal/model"
)

type AdminUserListRequest struct {
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
	Search   string `form:"search"`
	Banned   *bool  `form:"banned"`
}

type AdminUserResponse struct {
	ID             uint       `json:"id"`
	Username       string     `json:"username"`
	Email          string     `json:"email"`
	Role           string     `json:"role"`
	IsBanned       bool       `json:"is_banned"`
	BannedAt       *time.Time `json:"banned_at,omitempty"`
	BannedReason   string     `json:"banned_reason,omitempty"`
	EmailVerified  bool       `json:"email_verified"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	WorkflowCount  int64      `json:"workflow_count"`
	CommentCount   int64      `json:"comment_count"`
}

func ToAdminUserResponse(u *model.User) AdminUserResponse {
	return AdminUserResponse{
		ID:            u.ID,
		Username:      u.Username,
		Email:         u.Email,
		Role:          u.Role,
		IsBanned:      u.IsBanned,
		BannedAt:      u.BannedAt,
		BannedReason:  u.BannedReason,
		EmailVerified: u.EmailVerified,
		CreatedAt:     u.CreatedAt,
		UpdatedAt:     u.UpdatedAt,
	}
}

type BanUserRequest struct {
	Banned bool   `json:"banned" binding:"required"`
	Reason string `json:"reason"`
}

type UpdateUsernameRequest struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
}

type ResetPasswordRequest struct {
	Password string `json:"password" binding:"required,min=6,max=128"`
}

type AdminWorkflowListRequest struct {
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
	Search   string `form:"search"`
	Hidden   *bool  `form:"hidden"`
}

type AdminWorkflowResponse struct {
	ID           uint   `json:"id"`
	Title        string `json:"title"`
	UserID       uint   `json:"user_id"`
	Username     string `json:"username"`
	Category     string `json:"category"`
	IsPublic     bool   `json:"is_public"`
	IsHidden     bool   `json:"is_hidden"`
	HiddenReason string `json:"hidden_reason,omitempty"`
	ViewCount    int64  `json:"view_count"`
	LikeCount    int64  `json:"like_count"`
	StarCount    int64  `json:"star_count"`
	CommentCount int64  `json:"comment_count"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

func ToAdminWorkflowResponse(w *model.Workflow) AdminWorkflowResponse {
	resp := AdminWorkflowResponse{
		ID:           w.ID,
		Title:        w.Title,
		UserID:       w.UserID,
		Category:     w.Category,
		IsPublic:     w.IsPublic,
		IsHidden:     w.IsHidden,
		HiddenReason: w.HiddenReason,
		ViewCount:    w.ViewCount,
		LikeCount:    w.LikeCount,
		StarCount:    w.StarCount,
		CommentCount: w.CommentCount,
		CreatedAt:    w.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:    w.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if w.User != nil {
		resp.Username = w.User.Username
	}
	return resp
}

type HideWorkflowRequest struct {
	Hidden bool   `json:"hidden" binding:"required"`
	Reason string `json:"reason"`
}

type BlockModelRequest struct {
	Reason string `json:"reason"`
}

type AdminModelBlockResponse struct {
	ID             uint   `json:"id"`
	CivitaiModelID int    `json:"civitai_model_id"`
	ModelName      string `json:"model_name"`
	ModelType      string `json:"model_type"`
	BlockedBy      uint   `json:"blocked_by"`
	BlockedByUser  string `json:"blocked_by_user,omitempty"`
	Reason         string `json:"reason,omitempty"`
	CreatedAt      string `json:"created_at"`
}

func ToAdminModelBlockResponse(m *model.ModelBlock) AdminModelBlockResponse {
	resp := AdminModelBlockResponse{
		ID:             m.ID,
		CivitaiModelID: m.CivitaiModelID,
		ModelName:      m.ModelName,
		ModelType:      m.ModelType,
		BlockedBy:      m.BlockedBy,
		Reason:         m.Reason,
		CreatedAt:      m.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if m.BlockedByUser != nil {
		resp.BlockedByUser = m.BlockedByUser.Username
	}
	return resp
}

type SummarizeModelRequest struct {
	ConfigID          string `json:"config_id"`
	ConfigName        string `json:"config_name"`
	PersonaDescriptor string `json:"persona_descriptor"`
}

type AdminModelSummaryResponse struct {
	ID               uint   `json:"id"`
	CivitaiModelID   int    `json:"civitai_model_id"`
	SummaryText      string `json:"summary_text"`
	SummaryTextEn    string `json:"summary_text_en,omitempty"`
	PersonaID        string `json:"persona_id,omitempty"`
	IsHidden         bool   `json:"is_hidden"`
	Status           string `json:"status"`
	SummarizedBy     uint   `json:"summarized_by"`
	SummarizedByUser string `json:"summarized_by_user,omitempty"`
	SummarizedAt     string `json:"summarized_at"`
}

func ToAdminModelSummaryResponse(m *model.ModelSummary) AdminModelSummaryResponse {
	resp := AdminModelSummaryResponse{
		ID:             m.ID,
		CivitaiModelID: m.CivitaiModelID,
		SummaryText:    m.SummaryText,
		SummaryTextEn:  m.SummaryTextEn,
		PersonaID:      m.PersonaID,
		IsHidden:       m.IsHidden,
		Status:         m.Status,
		SummarizedBy:   m.SummarizedBy,
		SummarizedAt:   m.SummarizedAt.Format("2006-01-02T15:04:05Z"),
	}
	if m.SummarizedByUser != nil {
		resp.SummarizedByUser = m.SummarizedByUser.Username
	}
	return resp
}
