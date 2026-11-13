package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"wf-server/internal/config"

	"github.com/go-resty/resty/v2"
)

type CivitaiService struct {
	client       *resty.Client
	cacheService *CacheService
}

var ErrInvalidCivitaiArtifact = errors.New("invalid civitai artifact")

type DownloadURLResponse struct {
	URL string `json:"url"`
}

func NewCivitaiService(cfg config.CivitaiConfig, cacheService *CacheService) *CivitaiService {
	client := resty.New().
		SetBaseURL(cfg.BaseURL).
		SetTimeout(cfg.Timeout).
		SetRedirectPolicy(resty.NoRedirectPolicy()).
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
	NSFW        bool                  `json:"nsfw"`
	Tags        []string              `json:"tags"`
	Stats       CivitaiModelStats     `json:"stats"`
	Versions    []CivitaiModelVersion `json:"modelVersions"`
}

type CivitaiModelStats struct {
	DownloadCount   int `json:"downloadCount"`
	ThumbsUpCount   int `json:"thumbsUpCount"`
	ThumbsDownCount int `json:"thumbsDownCount"`
	CommentCount    int `json:"commentCount"`
}

type CivitaiModelVersion struct {
	ID           int64               `json:"id"`
	ModelID      int64               `json:"modelId"`
	Air          string              `json:"air"`
	Name         string              `json:"name"`
	Description  string              `json:"description"`
	DownloadURL  string              `json:"downloadUrl"`
	TrainedWords []string            `json:"trainedWords"`
	Files        []CivitaiModelFile  `json:"files"`
	Images       []CivitaiModelImage `json:"images"`
	BaseModel    string              `json:"baseModel"`
}

type CivitaiModelFile struct {
	ID               int64                    `json:"id"`
	Name             string                   `json:"name"`
	SizeKB           float64                  `json:"sizeKB"`
	Type             string                   `json:"type"`
	Primary          bool                     `json:"primary"`
	Hashes           CivitaiModelFileHashes   `json:"hashes"`
	Metadata         CivitaiModelFileMetadata `json:"metadata"`
	DownloadURL      string                   `json:"downloadUrl"`
	PickleScanResult string                   `json:"pickleScanResult"`
	VirusScanResult  string                   `json:"virusScanResult"`
}

type CivitaiModelFileHashes struct {
	AutoV1 string `json:"AutoV1"`
	AutoV2 string `json:"AutoV2"`
	SHA256 string `json:"SHA256"`
	CRC32  string `json:"CRC32"`
	BLAKE3 string `json:"BLAKE3"`
}

type CivitaiModelFileMetadata struct {
	Format string `json:"format"`
	Size   string `json:"size"`
	FP     string `json:"fp"`
}

type DownloadManifest struct {
	ModelID      int64      `json:"model_id"`
	VersionID    int64      `json:"version_id"`
	FileID       int64      `json:"file_id"`
	OriginalName string     `json:"original_name"`
	InstallName  string     `json:"install_name"`
	SizeBytes    int64      `json:"size_bytes"`
	SHA256       string     `json:"sha256"`
	FolderKey    string     `json:"folder_key"`
	DownloadURL  string     `json:"download_url"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
}

type CivitaiModelImage struct {
	URL    string `json:"url"`
	NSFW   string `json:"nsfw"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Type   string `json:"type"`
}

type CivitaiSearchResult struct {
	Items    []CivitaiModel `json:"items"`
	Metadata SearchMetadata `json:"metadata"`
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

func (s *CivitaiService) GetModel(modelID int64) (*CivitaiModel, error) {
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

func (s *CivitaiService) doGetModel(modelID int64) (*CivitaiModel, error) {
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

func (s *CivitaiService) GetModelVersion(versionID int64) (*CivitaiModelVersion, error) {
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

func (s *CivitaiService) doGetModelVersion(versionID int64) (*CivitaiModelVersion, error) {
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

func (s *CivitaiService) GetDownloadURL(versionID int64, fileID ...int64) (string, error) {
	downloadURL, err := s.downloadURL(versionID, fileID...)
	if err != nil {
		return "", err
	}
	return s.followDownloadRedirect(downloadURL)
}

func (s *CivitaiService) downloadURL(versionID int64, fileID ...int64) (string, error) {
	base, err := url.Parse(s.client.BaseURL)
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" || base.User != nil {
		return "", fmt.Errorf("invalid configured civitai base URL")
	}
	u := &url.URL{Scheme: base.Scheme, Host: base.Host, Path: fmt.Sprintf("/api/download/models/%d", versionID)}
	if len(fileID) > 0 && fileID[0] > 0 {
		u.RawQuery = url.Values{"fileId": {strconv.FormatInt(fileID[0], 10)}}.Encode()
	}
	return u.String(), nil
}

func (s *CivitaiService) GetDownloadManifest(modelID, versionID, fileID int64) (*DownloadManifest, error) {
	manifest, err := s.GetArtifactManifest(modelID, versionID, fileID)
	if err != nil {
		return nil, err
	}
	manifest.DownloadURL, err = s.GetDownloadURL(versionID, fileID)
	if err != nil {
		return nil, err
	}
	manifest.ExpiresAt = parseDownloadExpiry(manifest.DownloadURL)
	return manifest, nil
}

func (s *CivitaiService) GetArtifactManifest(modelID, versionID, fileID int64) (*DownloadManifest, error) {
	version, err := s.GetModelVersion(versionID)
	if err != nil {
		return nil, err
	}
	if version.ModelID != modelID {
		return nil, fmt.Errorf("%w: version does not belong to model", ErrInvalidCivitaiArtifact)
	}
	model, err := s.GetModel(modelID)
	if err != nil {
		return nil, err
	}
	if int64(model.ID) != modelID {
		return nil, fmt.Errorf("%w: model response ID does not match request", ErrInvalidCivitaiArtifact)
	}
	manifest, err := buildDownloadManifest(model.Type, version, fileID)
	if err != nil {
		return nil, err
	}
	manifest.ModelID = modelID
	return manifest, nil
}

var sha256Pattern = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

func buildDownloadManifest(modelType string, version *CivitaiModelVersion, fileID int64) (*DownloadManifest, error) {
	var file *CivitaiModelFile
	for i := range version.Files {
		if version.Files[i].ID == fileID {
			file = &version.Files[i]
			break
		}
	}
	if file == nil {
		return nil, fmt.Errorf("%w: file not found in version", ErrInvalidCivitaiArtifact)
	}
	name := path.Base(strings.ReplaceAll(strings.TrimSpace(file.Name), `\`, "/"))
	if name == "" || name == "." || !allowedModelExtension(path.Ext(name)) {
		return nil, fmt.Errorf("%w: unsupported file name", ErrInvalidCivitaiArtifact)
	}
	if !sha256Pattern.MatchString(file.Hashes.SHA256) {
		return nil, fmt.Errorf("%w: missing or invalid SHA256", ErrInvalidCivitaiArtifact)
	}
	if file.SizeKB <= 0 || file.SizeKB > float64(math.MaxInt64)/1024 {
		return nil, fmt.Errorf("%w: invalid file size", ErrInvalidCivitaiArtifact)
	}
	size := int64(math.Round(file.SizeKB * 1024))
	if size <= 0 {
		return nil, fmt.Errorf("%w: invalid file size", ErrInvalidCivitaiArtifact)
	}
	folder, ok := modelFolderKey(modelType, file.Type)
	if !ok {
		return nil, fmt.Errorf("%w: unsupported model type", ErrInvalidCivitaiArtifact)
	}
	return &DownloadManifest{
		VersionID: version.ID, FileID: file.ID, OriginalName: name,
		InstallName: fmt.Sprintf("%d-%s", file.ID, name), SizeBytes: size,
		SHA256: strings.ToLower(file.Hashes.SHA256), FolderKey: folder,
	}, nil
}

func allowedModelExtension(ext string) bool {
	switch strings.ToLower(ext) {
	case ".safetensors", ".ckpt", ".pt", ".pth", ".bin", ".gguf":
		return true
	default:
		return false
	}
}

func modelFolderKey(modelType, fileType string) (string, bool) {
	if strings.EqualFold(fileType, "VAE") {
		return "vae", true
	}
	switch strings.ToLower(strings.ReplaceAll(modelType, " ", "")) {
	case "checkpoint":
		return "checkpoints", true
	case "lora", "locon", "dora":
		return "loras", true
	case "textualinversion":
		return "embeddings", true
	case "vae":
		return "vae", true
	case "controlnet":
		return "controlnet", true
	case "upscaler":
		return "upscale_models", true
	case "hypernetwork":
		return "hypernetworks", true
	default:
		return "", false
	}
}

func parseDownloadExpiry(rawURL string) *time.Time {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil
	}
	q := u.Query()
	for _, key := range []string{"Expires", "expires", "expiry"} {
		if value := q.Get(key); value != "" {
			if unix, err := strconv.ParseInt(value, 10, 64); err == nil {
				t := time.Unix(unix, 0).UTC()
				return &t
			}
			if t, err := time.Parse(time.RFC3339, value); err == nil {
				t = t.UTC()
				return &t
			}
		}
	}
	if start, err := time.Parse("20060102T150405Z", q.Get("X-Amz-Date")); err == nil {
		if seconds, err := strconv.ParseInt(q.Get("X-Amz-Expires"), 10, 64); err == nil {
			t := start.Add(time.Duration(seconds) * time.Second).UTC()
			return &t
		}
	}
	return nil
}

func (s *CivitaiService) followDownloadRedirect(downloadURL string) (string, error) {
	return s.resolveRedirect(downloadURL)
}

func (s *CivitaiService) resolveRedirect(downloadURL string) (string, error) {
	configured, err := url.Parse(s.client.BaseURL)
	target, targetErr := url.Parse(downloadURL)
	if err != nil || targetErr != nil || configured.Scheme != target.Scheme || !strings.EqualFold(configured.Host, target.Host) {
		return "", fmt.Errorf("download URL is not on the configured civitai host")
	}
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
			parsed = target.ResolveReference(parsed)
		}
		if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return "", fmt.Errorf("invalid redirect URL scheme or host")
		}
		return parsed.String(), nil
	}

	return "", fmt.Errorf("unexpected status %d from %s", resp.StatusCode, downloadURL)
}

const defaultCivitaiRequestDelay = 100 * time.Millisecond
