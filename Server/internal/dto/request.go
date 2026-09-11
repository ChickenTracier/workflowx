package dto

type RegisterRequest struct {
	Username      string `json:"username" binding:"required,min=3,max=64"`
	Email         string `json:"email" binding:"required,email,max=128"`
	Password      string `json:"password" binding:"required,min=6,max=128"`
	AltchaPayload string `json:"altcha"`
}

type LoginRequest struct {
	Username      string `json:"username" binding:"required"`
	Password      string `json:"password" binding:"required"`
	AltchaPayload string `json:"altcha"`
}

type UpdateProfileRequest struct {
	AvatarURL string `json:"avatar_url"`
	Bio       string `json:"bio"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6,max=128"`
}

type CreateWorkflowRequest struct {
	Title        string                 `json:"title" binding:"required,max=256"`
	Description  string                 `json:"description"`
	WorkflowJSON string                 `json:"workflow_json" binding:"required"`
	CoverURL     string                 `json:"cover_url"`
	Category     string                 `json:"category"`
	Tags         string                 `json:"tags"`
	IsPublic     bool                   `json:"is_public"`
	ModelRefs    []CreateModelRefRequest `json:"model_refs"`
}

type CreateModelRefRequest struct {
	ModelName        string `json:"model_name"`
	ModelType        string `json:"model_type"`
	NodeID           string `json:"node_id"`
	CivitaiModelID   int    `json:"civitai_model_id"`
	CivitaiVersionID int    `json:"civitai_version_id"`
	DownloadURL      string `json:"download_url"`
	PreviewURL       string `json:"preview_url"`
}

type UpdateWorkflowRequest struct {
	Title        string `json:"title" binding:"max=256"`
	Description  string `json:"description"`
	WorkflowJSON string `json:"workflow_json"`
	CoverURL     string `json:"cover_url"`
	Category     string `json:"category"`
	Tags         string `json:"tags"`
	IsPublic     *bool  `json:"is_public"`
}

type CreateCommentRequest struct {
	Content  string `json:"content" binding:"required,max=2000"`
	ParentID *uint  `json:"parent_id"`
}

type ModelSearchRequest struct {
	Query  string `form:"query"`
	Tag    string `form:"tag"`
	Type   string `form:"type"`
	Page   int    `form:"page"`
	Limit  int    `form:"limit"`
	Cursor string `form:"cursor"`
}

type VerifyEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required,len=6"`
}

type VerifyCodeRequest struct {
	Code string `json:"code" binding:"required,len=6"`
}

type ResendCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
	Type  string `json:"type" binding:"oneof=register reset_password"`
}

type UpdateSettingsRequest struct {
	PrivateFavorites  *bool   `json:"private_favorites"`
	PreferredLanguage *string `json:"preferred_language"`
}
