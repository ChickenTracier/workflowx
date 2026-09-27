package service

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"wf-server/internal/model"

	"gorm.io/gorm"
)

type CacheService struct {
	cacheDB *gorm.DB
	ttl     atomic.Int64
}

func NewCacheService(db *gorm.DB, ttl time.Duration) *CacheService {
	db.AutoMigrate(&model.CivitaiCache{}, &model.CivitaiLocalIndex{})
	s := &CacheService{cacheDB: db}
	s.ttl.Store(int64(ttl))
	return s
}

func (s *CacheService) SetTTL(ttl time.Duration) {
	s.ttl.Store(int64(ttl))
}

func (s *CacheService) getTTL() time.Duration {
	return time.Duration(s.ttl.Load())
}

func (s *CacheService) StartCleanupJob(interval time.Duration) {
	go func() {
		for {
			time.Sleep(interval)
			s.cacheDB.Where("expires_at <= ?", time.Now()).Delete(&model.CivitaiCache{})
		}
	}()
}

func buildCacheKey(base string, params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	sb.WriteString(base)
	for _, k := range keys {
		sb.WriteString("|")
		sb.WriteString(k)
		sb.WriteString("=")
		sb.WriteString(params[k])
	}
	return fmt.Sprintf("%x", md5.Sum([]byte(sb.String())))
}

func (s *CacheService) Get(key string) (string, bool) {
	var cache model.CivitaiCache
	err := s.cacheDB.Where("cache_key = ? AND expires_at > ?", key, time.Now()).First(&cache).Error
	if err != nil {
		return "", false
	}

	s.cacheDB.Model(&cache).UpdateColumn("hit_count", gorm.Expr("hit_count + 1"))

	return cache.Response, true
}

func (s *CacheService) Set(key, response string) {
	var existing model.CivitaiCache
	err := s.cacheDB.Where("cache_key = ?", key).First(&existing).Error
	if err == nil {
		s.cacheDB.Model(&existing).Updates(map[string]interface{}{
			"response":   response,
			"expires_at": time.Now().Add(s.getTTL()),
			"hit_count":  gorm.Expr("hit_count + 1"),
		})
		return
	}

	s.cacheDB.Create(&model.CivitaiCache{
		CacheKey:  key,
		Response:  response,
		ExpiresAt: time.Now().Add(s.getTTL()),
	})
}

func (s *CacheService) IndexSearchResults(items []CivitaiModel) {
	for _, item := range items {
		var imgURL string
		fileCount := 0
		var versionID int64
		if len(item.Versions) > 0 {
			versionID = item.Versions[0].ID
			fileCount = len(item.Versions[0].Files)
			if len(item.Versions[0].Images) > 0 {
				imgURL = item.Versions[0].Images[0].URL
			}
		}

		desc := item.Description
		if len(desc) > 500 {
			desc = desc[:500]
		}

		var existing model.CivitaiLocalIndex
		err := s.cacheDB.Where("model_id = ?", item.ID).First(&existing).Error
		if err == nil {
			s.cacheDB.Model(&existing).Updates(map[string]interface{}{
				"name":           item.Name,
				"description":    desc,
				"type":           item.Type,
				"image_url":      imgURL,
				"file_count":     fileCount,
				"version_id":     versionID,
				"download_count": item.Stats.DownloadCount,
				"indexed_at":     time.Now(),
			})
		} else {
			s.cacheDB.Create(&model.CivitaiLocalIndex{
				ModelID:       item.ID,
				Name:          item.Name,
				Description:   desc,
				Type:          item.Type,
				ImageURL:      imgURL,
				FileCount:     fileCount,
				VersionID:     versionID,
				DownloadCount: item.Stats.DownloadCount,
				IndexedAt:     time.Now(),
			})
		}
	}
}

type LocalSearchResult struct {
	Items    []CivitaiModel `json:"items"`
	Metadata SearchMetadata `json:"metadata"`
}

func (s *CacheService) BrowseLocal(modelType string, page, limit int) (*LocalSearchResult, int64, error) {
	var total int64
	var indices []model.CivitaiLocalIndex

	countTx := s.cacheDB.Model(&model.CivitaiLocalIndex{})
	if modelType != "" {
		countTx = countTx.Where("type = ?", modelType)
	}
	countTx.Count(&total)

	if total == 0 {
		return nil, 0, nil
	}

	offset := (page - 1) * limit
	dataTx := s.cacheDB.Model(&model.CivitaiLocalIndex{})
	if modelType != "" {
		dataTx = dataTx.Where("type = ?", modelType)
	}
	err := dataTx.Order("download_count DESC").
		Offset(offset).
		Limit(limit).
		Find(&indices).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]CivitaiModel, len(indices))
	for i, idx := range indices {
		items[i] = CivitaiModel{
			ID:          idx.ModelID,
			Name:        idx.Name,
			Description: idx.Description,
			Type:        idx.Type,
			Stats:       CivitaiModelStats{DownloadCount: idx.DownloadCount},
			Versions: []CivitaiModelVersion{
				{
					ID: idx.VersionID,
					Images: []CivitaiModelImage{
						{URL: idx.ImageURL},
					},
					Files: make([]CivitaiModelFile, idx.FileCount),
				},
			},
		}
	}

	return &LocalSearchResult{
		Items: items,
		Metadata: SearchMetadata{
			TotalItems:  int(total),
			CurrentPage: page,
			PageSize:    limit,
			TotalPages:  (int(total) + limit - 1) / limit,
		},
	}, total, nil
}

func (s *CacheService) SearchLocal(query string, modelType string, limit int) (*LocalSearchResult, error) {
	var indices []model.CivitaiLocalIndex
	searchTerm := "%" + query + "%"

	tx := s.cacheDB.Where("(name LIKE ? OR description LIKE ?)", searchTerm, searchTerm)
	if modelType != "" {
		tx = tx.Where("type = ?", modelType)
	}

	err := tx.
		Order("download_count DESC").
		Limit(limit).
		Find(&indices).Error
	if err != nil || len(indices) == 0 {
		return nil, err
	}

	items := make([]CivitaiModel, len(indices))
	for i, idx := range indices {
		items[i] = CivitaiModel{
			ID:          idx.ModelID,
			Name:        idx.Name,
			Description: idx.Description,
			Type:        idx.Type,
			Stats:       CivitaiModelStats{DownloadCount: idx.DownloadCount},
			Versions: []CivitaiModelVersion{
				{
					ID: idx.VersionID,
					Images: []CivitaiModelImage{
						{URL: idx.ImageURL},
					},
					Files: make([]CivitaiModelFile, idx.FileCount),
				},
			},
		}
	}

	return &LocalSearchResult{
		Items: items,
		Metadata: SearchMetadata{
			TotalItems: len(items),
			PageSize:   len(items),
			TotalPages: 1,
		},
	}, nil
}

type FavoriteModel struct {
	ID            int
	Name          string
	Description   string
	ImageURL      string
	Type          string
	DownloadCount int
}

func (s *CacheService) GetModelsByIDs(ids []int) []FavoriteModel {
	var indices []model.CivitaiLocalIndex
	s.cacheDB.Where("model_id IN ?", ids).Find(&indices)
	results := make([]FavoriteModel, len(indices))
	for i, idx := range indices {
		results[i] = FavoriteModel{
			ID:            idx.ModelID,
			Name:          idx.Name,
			Description:   idx.Description,
			ImageURL:      idx.ImageURL,
			Type:          idx.Type,
			DownloadCount: idx.DownloadCount,
		}
	}
	return results
}

func (s *CacheService) GetCached(key string, fetcher func() (interface{}, error)) (interface{}, error) {
	if cached, ok := s.Get(key); ok {
		var result json.RawMessage
		if err := json.Unmarshal([]byte(cached), &result); err == nil {
			return result, nil
		}
	}

	data, err := fetcher()
	if err != nil {
		return nil, err
	}

	if jsonBytes, err := json.Marshal(data); err == nil {
		s.Set(key, string(jsonBytes))
	}

	return data, nil
}
