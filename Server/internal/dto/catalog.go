package dto

type ModelCatalogItem struct {
	CivitaiModelID int      `json:"civitai_model_id"`
	Name           string   `json:"name"`
	Type           string   `json:"type"`
	BaseModel      string   `json:"base_model,omitempty"`
	Description    string   `json:"description,omitempty"`
	Summary        string   `json:"summary,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	TriggerWords   []string `json:"trigger_words,omitempty"`
	DownloadCount  int      `json:"download_count"`
	ThumbsUp       int      `json:"thumbs_up"`
	ThumbsDown     int      `json:"thumbs_down"`
	CommentCount   int      `json:"comment_count"`
	NSFW           bool     `json:"nsfw"`
	FileName       string   `json:"file_name,omitempty"`
	DownloadURL    string   `json:"download_url,omitempty"`
	InstalledName  string   `json:"installed_name,omitempty"`
	Installed      bool     `json:"installed"`
	Missing        bool     `json:"missing,omitempty"`
	Score          float64  `json:"-"`
}

type MissingModel struct {
	CivitaiModelID int    `json:"civitai_model_id,omitempty"`
	Name           string `json:"name"`
	Type           string `json:"type,omitempty"`
	BaseModel      string `json:"base_model,omitempty"`
	FileName       string `json:"file_name,omitempty"`
	DownloadURL    string `json:"download_url,omitempty"`
	Reason         string `json:"reason"`
}
