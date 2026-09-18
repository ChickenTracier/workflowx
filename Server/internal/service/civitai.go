package service

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"sort"
	"time"

	"wf-server/internal/config"

	"github.com/go-resty/resty/v2"
)

type CivitaiService struct {
	client       *resty.Client
	cacheService *CacheService
}

type DownloadURLResponse struct {
	URL string `json:"url"`
}

func NewCivitaiService(cfg config.CivitaiConfig, cacheService *CacheService) *CivitaiService {
	client := resty.New().
		SetBaseURL(cfg.BaseURL).
		SetTimeout(cfg.Timeout).
		SetHeader("User-Agent", "WorkflowX/1.0")

	if cfg.EnableProxy && cfg.ProxyURL != "" {
		client.SetProxy(cfg.ProxyURL)
	}

	if cfg.APIKey != "" {
		client.SetHeader("Authorization", "Bearer "+cfg.APIKey)
	}

	return &CivitaiService{client: client, cacheService: cacheService}
}

func (s *CivitaiService) ReloadConfig(cfg *config.Config) {
	c := cfg.Civitai
	if c.BaseURL != "" {
		s.client.SetBaseURL(c.BaseURL)
	}
	if c.Timeout > 0 {
		s.client.SetTimeout(c.Timeout)
	}
	if c.APIKey != "" {
		s.client.SetHeader("Authorization", "Bearer "+c.APIKey)
	} else {
		s.client.SetHeader("Authorization", "")
	}
	if c.EnableProxy && c.ProxyURL != "" {
		s.client.SetProxy(c.ProxyURL)
	} else {
		s.client.RemoveProxy()
	}
	if s.cacheService != nil {
		s.cacheService.SetTTL(c.CacheTTL)
	}
}

type CivitaiModel struct {
	ID          int                   `json:"id"`
	Name        string                `json:"name"`
	Description string                `json:"description"`
	Type        string                `json:"type"`
	Stats       CivitaiModelStats     `json:"stats"`
	Versions    []CivitaiModelVersion `json:"modelVersions"`
}

type CivitaiModelStats struct {
	DownloadCount  int `json:"downloadCount"`
	ThumbsUpCount  int `json:"thumbsUpCount"`
	ThumbsDownCount int `json:"thumbsDownCount"`
	CommentCount   int `json:"commentCount"`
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
	ID               int     `json:"id"`
	Name             string  `json:"name"`
	SizeKB           float64 `json:"sizeKB"`
	Type             string  `json:"type"`
	DownloadURL      string  `json:"downloadUrl"`
	PickleScanResult string  `json:"pickleScanResult"`
	VirusScanResult  string  `json:"virusScanResult"`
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
	if params.Limit <= 0 {
		params.Limit = 20
	}
	if params.Page < 1 {
		params.Page = 1
	}

	if params.Query == "" && params.Cursor == "" && s.cacheService != nil {
		localResult, _, err := s.cacheService.BrowseLocal(params.Type, params.Page, params.Limit)
		if err != nil {
			return nil, err
		}
		if localResult != nil {
			return &CivitaiSearchResult{
				Items:    localResult.Items,
				Metadata: localResult.Metadata,
			}, nil
		}
	}

	cacheKey := buildCacheKey("/models", map[string]string{
		"query":  params.Query,
		"tag":    params.Tag,
		"type":   params.Type,
		"page":   fmt.Sprintf("%d", params.Page),
		"limit":  fmt.Sprintf("%d", params.Limit),
		"cursor": params.Cursor,
	})

	var cachedResult *CivitaiSearchResult
	if s.cacheService != nil && params.Query != "" {
		if cached, ok := s.cacheService.Get(cacheKey); ok {
			var result CivitaiSearchResult
			if err := json.Unmarshal([]byte(cached), &result); err == nil {
				cachedResult = &result
			}
		}
	}

	if cachedResult != nil {
		return cachedResult, nil
	}

	if params.Query != "" && params.Cursor != "" {
		result, err := s.doSearchModels(params)
		if err != nil {
			return nil, err
		}
		if s.cacheService != nil {
			go s.cacheService.Set(cacheKey, marshalTruncated(result))
		}
		return result, nil
	}

	if params.Query == "" && params.Cursor == "" {
		result, err := s.doSearchModels(params)
		if err != nil {
			return nil, err
		}
		if s.cacheService != nil {
			if len(result.Items) > 0 {
				go s.cacheService.IndexSearchResults(result.Items)
			}
			go s.cacheService.Set(cacheKey, marshalTruncated(result))
		}
		return result, nil
	}

	if params.Query != "" && s.cacheService != nil {
		var remoteResult *CivitaiSearchResult
		var remoteErr error
		var localResult *LocalSearchResult
		done := make(chan struct{}, 2)

		go func() {
			remoteResult, remoteErr = s.doSearchModels(params)
			done <- struct{}{}
		}()
		go func() {
			localResult, _ = s.cacheService.SearchLocal(params.Query, params.Type, params.Limit*2)
			done <- struct{}{}
		}()

		<-done
		<-done

		if remoteErr != nil {
			if localResult != nil && len(localResult.Items) > 0 {
				return resultFromLocal(localResult), nil
			}
			return nil, remoteErr
		}

		go s.cacheService.Set(cacheKey, marshalTruncated(remoteResult))

		if localResult != nil && len(localResult.Items) > 0 {
			merged := mergeResults(resultFromRemote(remoteResult), localResult)
			merged.Items = trimItems(merged.Items, params.Limit)
			return merged, nil
		}

		return resultFromRemote(remoteResult), nil
	}

	result, err := s.doSearchModels(params)

	if err != nil && params.Query != "" && s.cacheService != nil {
		return s.searchLocalFallback(params)
	}

	if err != nil {
		return nil, err
	}

	if s.cacheService != nil {
		if params.Query == "" {
			go s.cacheService.IndexSearchResults(result.Items)
		}
		go s.cacheService.Set(cacheKey, marshalTruncated(result))
	}

	return result, nil
}

func (s *CivitaiService) searchLocalFallback(params ModelSearchParams) (*CivitaiSearchResult, error) {
	limit := params.Limit
	if limit <= 0 {
		limit = 20
	}
	local, err := s.cacheService.SearchLocal(params.Query, params.Type, limit)
	if err != nil {
		return nil, err
	}
	return &CivitaiSearchResult{
		Items: local.Items,
		Metadata: SearchMetadata{
			TotalItems:  local.Metadata.TotalItems,
			PageSize:    local.Metadata.PageSize,
			TotalPages:  1,
			CurrentPage: 1,
		},
	}, nil
}

func mergeResults(remote *CivitaiSearchResult, local *LocalSearchResult) *CivitaiSearchResult {
	seen := make(map[int]bool)
	merged := make([]CivitaiModel, 0, len(remote.Items)+len(local.Items))

	for _, item := range remote.Items {
		seen[item.ID] = true
		merged = append(merged, item)
	}
	for _, item := range local.Items {
		if !seen[item.ID] {
			merged = append(merged, item)
		}
	}

	sort.Slice(merged, func(i, j int) bool {
		return merged[i].Stats.DownloadCount > merged[j].Stats.DownloadCount
	})

	return &CivitaiSearchResult{
		Items:    merged,
		Metadata: remote.Metadata,
	}
}

func resultFromRemote(remote *CivitaiSearchResult) *CivitaiSearchResult {
	return &CivitaiSearchResult{
		Items:    remote.Items,
		Metadata: remote.Metadata,
	}
}

func resultFromLocal(local *LocalSearchResult) *CivitaiSearchResult {
	return &CivitaiSearchResult{
		Items:    local.Items,
		Metadata: local.Metadata,
	}
}

func marshalTruncated(result *CivitaiSearchResult) string {
	truncated := *result
	truncated.Items = make([]CivitaiModel, len(result.Items))
	copy(truncated.Items, result.Items)
	for i := range truncated.Items {
		if len(truncated.Items[i].Description) > 500 {
			truncated.Items[i].Description = truncated.Items[i].Description[:500]
		}
	}
	b, err := json.Marshal(&truncated)
	if err != nil {
		log.Printf("[cache] marshal truncated failed: %v", err)
		return ""
	}
	return string(b)
}

func trimItems(items []CivitaiModel, limit int) []CivitaiModel {
	if limit > 0 && len(items) > limit {
		return items[:limit]
	}
	return items
}

func (s *CivitaiService) doSearchModels(params ModelSearchParams) (*CivitaiSearchResult, error) {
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
	cacheKey := fmt.Sprintf("model_%d", modelID)
	if s.cacheService != nil {
		if cached, ok := s.cacheService.Get(cacheKey); ok {
			var model CivitaiModel
			if err := json.Unmarshal([]byte(cached), &model); err == nil {
				return &model, nil
			}
		}
	}

	result, err := s.doGetModel(modelID)
	if err != nil {
		return nil, err
	}

	if s.cacheService != nil {
		if jsonBytes, err2 := json.Marshal(result); err2 == nil {
			s.cacheService.Set(cacheKey, string(jsonBytes))
		}
	}

	return result, nil
}

func (s *CivitaiService) doGetModel(modelID int) (*CivitaiModel, error) {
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
	cacheKey := fmt.Sprintf("model_version_%d", versionID)
	if s.cacheService != nil {
		if cached, ok := s.cacheService.Get(cacheKey); ok {
			var version CivitaiModelVersion
			if err := json.Unmarshal([]byte(cached), &version); err == nil {
				return &version, nil
			}
		}
	}

	result, err := s.doGetModelVersion(versionID)
	if err != nil {
		return nil, err
	}

	if s.cacheService != nil {
		if jsonBytes, err2 := json.Marshal(result); err2 == nil {
			s.cacheService.Set(cacheKey, string(jsonBytes))
		}
	}

	return result, nil
}

func (s *CivitaiService) doGetModelVersion(versionID int) (*CivitaiModelVersion, error) {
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

func (s *CivitaiService) ResolveDownloadURL(rawURL string) (string, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parse url: %w", err)
	}
	downloadPath := parsedURL.Path
	if parsedURL.RawQuery != "" {
		downloadPath += "?" + parsedURL.RawQuery
	}

	if parsedURL.Scheme != "" && parsedURL.Host != "" {
		downloadURL := fmt.Sprintf("%s://%s%s", parsedURL.Scheme, parsedURL.Host, downloadPath)
		return s.followDownloadRedirect(downloadURL)
	}

	base, err := url.Parse(s.client.BaseURL)
	if err != nil || base == nil {
		base = &url.URL{Scheme: "https", Host: "civitai.com"}
	}
	downloadURL := fmt.Sprintf("%s://%s%s", base.Scheme, base.Host, downloadPath)
	return s.followDownloadRedirect(downloadURL)
}

func (s *CivitaiService) GetDownloadURL(versionID int, fileID ...int) (string, error) {
	rawBase := s.client.BaseURL
	base, err := url.Parse(rawBase)
	if err != nil || base == nil {
		base = &url.URL{Scheme: "https", Host: "civitai.com"}
	}
	downloadURL := fmt.Sprintf("%s://%s/api/download/models/%d", base.Scheme, base.Host, versionID)
	if len(fileID) > 0 && fileID[0] > 0 {
		downloadURL = fmt.Sprintf("%s?fileId=%d", downloadURL, fileID[0])
	}
	return s.followDownloadRedirect(downloadURL)
}

func (s *CivitaiService) followDownloadRedirect(downloadURL string) (string, error) {
	return s.resolveRedirect(downloadURL)
}

func (s *CivitaiService) resolveRedirect(downloadURL string) (string, error) {
	httpClient := &http.Client{
		Timeout: s.client.GetClient().Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	if tr := s.client.GetClient().Transport; tr != nil {
		httpClient.Transport = tr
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
		return "", fmt.Errorf("download request to %s failed: %w", downloadURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		body := make([]byte, 512)
		n, _ := resp.Body.Read(body)
		return "", fmt.Errorf("upstream error %d from %s: %s", resp.StatusCode, downloadURL, string(body[:n]))
	}

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("auth or access denied %d from %s", resp.StatusCode, downloadURL)
	}

	if resp.StatusCode >= 300 {
		location := resp.Header.Get("Location")
		if location == "" {
			return "", fmt.Errorf("redirect %d from %s but no Location header", resp.StatusCode, downloadURL)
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

	return "", fmt.Errorf("unexpected status %d from %s", resp.StatusCode, downloadURL)
}

const defaultCivitaiRequestDelay = 100 * time.Millisecond
