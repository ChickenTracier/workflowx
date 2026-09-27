package dto

import "wf-server/internal/model"

type UserResponse struct {
	ID                uint   `json:"id"`
	Username          string `json:"username"`
	Email             string `json:"email,omitempty"`
	EmailVerified     bool   `json:"email_verified"`
	AvatarURL         string `json:"avatar_url,omitempty"`
	Bio               string `json:"bio,omitempty"`
	Role              string `json:"role"`
	PrivateFavorites  bool   `json:"private_favorites"`
	PreferredLanguage string `json:"preferred_language"`
}

func ToUserResponse(u *model.User) UserResponse {
	return UserResponse{
		ID:                u.ID,
		Username:          u.Username,
		Email:             u.Email,
		EmailVerified:     u.EmailVerified,
		AvatarURL:         u.AvatarURL,
		Bio:               u.Bio,
		Role:              u.Role,
		PrivateFavorites:  u.PrivateFavorites,
		PreferredLanguage: u.PreferredLanguage,
	}
}

func ToPublicUserResponse(u *model.User) UserResponse {
	return UserResponse{
		ID:        u.ID,
		Username:  u.Username,
		AvatarURL: u.AvatarURL,
		Bio:       u.Bio,
	}
}

type AuthResponse struct {
	User         UserResponse `json:"user"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
}

type WorkflowResponse struct {
	ID           uint               `json:"id"`
	User         UserResponse       `json:"user,omitempty"`
	Title        string             `json:"title"`
	Description  string             `json:"description,omitempty"`
	WorkflowJSON string             `json:"workflow_json,omitempty"`
	CoverURL     string             `json:"cover_url,omitempty"`
	Category     string             `json:"category,omitempty"`
	Tags         string             `json:"tags,omitempty"`
	IsPublic     bool               `json:"is_public"`
	ViewCount    int64              `json:"view_count"`
	LikeCount    int64              `json:"like_count"`
	StarCount    int64              `json:"star_count"`
	CommentCount int64              `json:"comment_count"`
	IsLiked      bool               `json:"is_liked"`
	IsStarred    bool               `json:"is_starred"`
	ModelRefs    []ModelRefResponse `json:"model_refs,omitempty"`
	CreatedAt    string             `json:"created_at"`
	UpdatedAt    string             `json:"updated_at"`
}

func ToWorkflowResponse(w *model.Workflow, modelRefs []model.ModelRef, isLiked, isStarred bool) WorkflowResponse {
	resp := WorkflowResponse{
		ID:           w.ID,
		Title:        w.Title,
		Description:  w.Description,
		WorkflowJSON: w.WorkflowJSON,
		CoverURL:     w.CoverURL,
		Category:     w.Category,
		Tags:         w.Tags,
		IsPublic:     w.IsPublic,
		ViewCount:    w.ViewCount,
		LikeCount:    w.LikeCount,
		StarCount:    w.StarCount,
		CommentCount: w.CommentCount,
		IsLiked:      isLiked,
		IsStarred:    isStarred,
		ModelRefs:    ToModelRefResponses(modelRefs),
		CreatedAt:    w.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:    w.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if w.User != nil {
		resp.User = ToPublicUserResponse(w.User)
	}
	return resp
}

type ModelRefResponse struct {
	ID                uint   `json:"id"`
	CivitaiModelID    int64  `json:"civitai_model_id"`
	CivitaiVersionID  int64  `json:"civitai_version_id"`
	CivitaiFileID     int64  `json:"civitai_file_id"`
	FileName          string `json:"file_name"`
	WorkflowModelPath string `json:"workflow_model_path"`
	FolderKey         string `json:"folder_key"`
	SHA256            string `json:"sha256"`
	ExpectedSizeBytes int64  `json:"expected_size_bytes"`
	ModelName         string `json:"model_name"`
	ModelType         string `json:"model_type"`
	DownloadURL       string `json:"download_url"`
	PreviewURL        string `json:"preview_url"`
	NodeID            string `json:"node_id"`
}

func ToModelRefResponse(r model.ModelRef) ModelRefResponse {
	return ModelRefResponse{
		ID:                r.ID,
		CivitaiModelID:    r.CivitaiModelID,
		CivitaiVersionID:  r.CivitaiVersionID,
		CivitaiFileID:     r.CivitaiFileID,
		FileName:          r.FileName,
		WorkflowModelPath: r.WorkflowModelPath,
		FolderKey:         r.FolderKey,
		SHA256:            r.SHA256,
		ExpectedSizeBytes: r.ExpectedSizeBytes,
		ModelName:         r.ModelName,
		ModelType:         r.ModelType,
		DownloadURL:       r.DownloadURL,
		PreviewURL:        r.PreviewURL,
		NodeID:            r.NodeID,
	}
}

func ToModelRefResponses(refs []model.ModelRef) []ModelRefResponse {
	if refs == nil {
		return []ModelRefResponse{}
	}
	res := make([]ModelRefResponse, len(refs))
	for i, r := range refs {
		res[i] = ToModelRefResponse(r)
	}
	return res
}

type CommentResponse struct {
	ID        uint         `json:"id"`
	User      UserResponse `json:"user,omitempty"`
	Content   string       `json:"content"`
	ParentID  *uint        `json:"parent_id,omitempty"`
	CreatedAt string       `json:"created_at"`
}

func ToCommentResponse(c *model.Comment) CommentResponse {
	resp := CommentResponse{
		ID:        c.ID,
		Content:   c.Content,
		ParentID:  c.ParentID,
		CreatedAt: c.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if c.User != nil {
		resp.User = ToPublicUserResponse(c.User)
	}
	return resp
}

func ToCommentResponses(comments []model.Comment) []CommentResponse {
	if comments == nil {
		return []CommentResponse{}
	}
	res := make([]CommentResponse, len(comments))
	for i, c := range comments {
		res[i] = ToCommentResponse(&c)
	}
	return res
}
