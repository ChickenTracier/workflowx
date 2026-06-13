package dto

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Email    string `json:"email" binding:"required,email,max=128"`
	Password string `json:"password" binding:"required,min=6,max=128"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UpdateProfileRequest struct {
	AvatarURL string `json:"avatar_url"`
	Bio       string `json:"bio"`
}

type CreateWorkflowRequest struct {
	Title        string `json:"title" binding:"required,max=256"`
	Description  string `json:"description"`
	WorkflowJSON string `json:"workflow_json" binding:"required"`
	CoverURL     string `json:"cover_url"`
	Category     string `json:"category"`
	Tags         string `json:"tags"`
	IsPublic     bool   `json:"is_public"`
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
	Query   string `form:"query"`
	Tag     string `form:"tag"`
	Type    string `form:"type"`
	Page    int    `form:"page,default=1"`
	Limit   int    `form:"limit,default=20"`
}
