package service

import (
	"encoding/json"
	"fmt"
	"time"

	"wf-server/internal/config"

	"github.com/go-resty/resty/v2"
)

type CivitaiService struct {
	client *resty.Client
}

func NewCivitaiService(cfg config.CivitaiConfig) *CivitaiService {
	client := resty.New().
		SetBaseURL(cfg.BaseURL).
		SetTimeout(cfg.Timeout).
		SetHeader("User-Agent", "WF-Server/1.0")

	if cfg.ProxyURL != "" {
		client.SetProxy(cfg.ProxyURL)
	}

	if cfg.APIKey != "" {
		client.SetHeader("Authorization", "Bearer "+cfg.APIKey)
	}

	return &CivitaiService{client: client}
}

type CivitaiModel struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"`

	Versions []CivitaiModelVersion `json:"modelVersions"`
}

type CivitaiModelVersion struct {
	ID          int                    `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	DownloadURL string                 `json:"downloadUrl"`
	TrainedWords []string              `json:"trainedWords"`
	Files       []CivitaiModelFile     `json:"files"`
	Images      []CivitaiModelImage    `json:"images"`
	BaseModel   string                 `json:"baseModel"`
}

type CivitaiModelFile struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	SizeKB   float64 `json:"sizeKB"`
	Type     string `json:"type"`
	PickleScanResult string `json:"pickleScanResult"`
	VirusScanResult  string `json:"virusScanResult"`
}

type CivitaiModelImage struct {
	URL    string `json:"url"`
	NSFW   string `json:"nsfw"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Type   string `json:"type"`
}

type CivitaiSearchResult struct {
	Items      []CivitaiModel `json:"items"`
	Metadata   SearchMetadata `json:"metadata"`
}

type SearchMetadata struct {
	TotalItems int `json:"totalItems"`
	CurrentPage int `json:"currentPage"`
	PageSize   int `json:"pageSize"`
	TotalPages int `json:"totalPages"`
}

type ModelSearchParams struct {
	Query string
	Tag   string
	Type  string
	Page  int
	Limit int
}

func (s *CivitaiService) SearchModels(params ModelSearchParams) (*CivitaiSearchResult, error) {
	req := s.client.R().SetQueryParam("query", params.Query)

	if params.Tag != "" {
		req.SetQueryParam("tag", params.Tag)
	}
	if params.Type != "" {
		req.SetQueryParam("type", params.Type)
	}
	if params.Page > 0 {
		req.SetQueryParam("page", fmt.Sprintf("%d", params.Page))
	}
	if params.Limit > 0 {
		req.SetQueryParam("limit", fmt.Sprintf("%d", params.Limit))
	}

	resp, err := req.Get("/models")
	if err != nil {
		return nil, fmt.Errorf("civitai request failed: %w", err)
	}
	if !resp.IsSuccess() {
		return nil, fmt.Errorf("civitai returned status %d: %s", resp.StatusCode(), resp.String())
	}

	var result CivitaiSearchResult
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("parse civitai response: %w", err)
	}
	return &result, nil
}

func (s *CivitaiService) GetModel(modelID int) (*CivitaiModel, error) {
	resp, err := s.client.R().Get(fmt.Sprintf("/models/%d", modelID))
	if err != nil {
		return nil, fmt.Errorf("civitai request failed: %w", err)
	}
	if !resp.IsSuccess() {
		return nil, fmt.Errorf("civitai returned status %d: %s", resp.StatusCode(), resp.String())
	}

	var model CivitaiModel
	if err := json.Unmarshal(resp.Body(), &model); err != nil {
		return nil, fmt.Errorf("parse civitai response: %w", err)
	}
	return &model, nil
}

func (s *CivitaiService) GetModelVersion(versionID int) (*CivitaiModelVersion, error) {
	resp, err := s.client.R().Get(fmt.Sprintf("/model-versions/%d", versionID))
	if err != nil {
		return nil, fmt.Errorf("civitai request failed: %w", err)
	}
	if !resp.IsSuccess() {
		return nil, fmt.Errorf("civitai returned status %d: %s", resp.StatusCode(), resp.String())
	}

	var version CivitaiModelVersion
	if err := json.Unmarshal(resp.Body(), &version); err != nil {
		return nil, fmt.Errorf("parse civitai response: %w", err)
	}
	return &version, nil
}

const defaultCivitaiRequestDelay = 100 * time.Millisecond
