package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"wf-server/internal/config"

	"github.com/go-resty/resty/v2"
)

type CivitaiService struct {
	client *resty.Client
}

type DownloadURLResponse struct {
	URL string `json:"url"`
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
	TotalItems  int    `json:"totalItems"`
	CurrentPage int    `json:"currentPage"`
	PageSize    int    `json:"pageSize"`
	TotalPages  int    `json:"totalPages"`
	NextCursor  string `json:"nextCursor"`
	NextPage    string `json:"nextPage"`
}

type ModelSearchParams struct {
	Query  string
	Tag    string
	Type   string
	Page   int
	Limit  int
	Cursor string
}

func (s *CivitaiService) SearchModels(params ModelSearchParams) (*CivitaiSearchResult, error) {
	req := s.client.R()

	if params.Query != "" {
		req.SetQueryParam("query", params.Query)
	}
	if params.Tag != "" {
		req.SetQueryParam("tag", params.Tag)
	}
	if params.Type != "" {
		req.SetQueryParam("type", params.Type)
	}
	if params.Limit > 0 {
		req.SetQueryParam("limit", fmt.Sprintf("%d", params.Limit))
	}

	if params.Query != "" {
		if params.Cursor != "" {
			req.SetQueryParam("cursor", params.Cursor)
		}
	} else {
		if params.Page > 0 {
			req.SetQueryParam("page", fmt.Sprintf("%d", params.Page))
		}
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

func (s *CivitaiService) GetDownloadURL(versionID int) (string, error) {
	rawBase := s.client.BaseURL
	base, _ := url.Parse(rawBase)
	if base == nil {
		base = &url.URL{Scheme: "https", Host: "civitai.com"}
	}
	downloadURL := fmt.Sprintf("%s://%s/api/download/models/%d", base.Scheme, base.Host, versionID)

	httpClient := &http.Client{
		Timeout: s.client.GetClient().Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	if s.client.GetClient().Transport != nil {
		httpClient.Transport = s.client.GetClient().Transport
	}

	req, err := http.NewRequest("GET", downloadURL, nil)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("User-Agent", "WF-Server/1.0")
	if token := s.client.Header.Get("Authorization"); token != "" {
		req.Header.Set("Authorization", token)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("download request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusFound && resp.StatusCode != http.StatusTemporaryRedirect && resp.StatusCode != http.StatusMovedPermanently {
		return "", fmt.Errorf("unexpected status %d, expected redirect", resp.StatusCode)
	}

	location := resp.Header.Get("Location")
	if location == "" {
		return "", fmt.Errorf("no redirect location found in response")
	}

	parsed, err := url.Parse(location)
	if err != nil {
		return "", fmt.Errorf("invalid redirect url: %w", err)
	}

	if parsed.Host == "" {
		base, _ := url.Parse(s.client.BaseURL)
		if base != nil {
			location = base.ResolveReference(parsed).String()
		}
	}

	return location, nil
}

const defaultCivitaiRequestDelay = 100 * time.Millisecond
