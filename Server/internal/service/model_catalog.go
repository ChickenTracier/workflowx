package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"wf-server/internal/dto"
	"wf-server/internal/model"
	"wf-server/internal/repository"
)

type ModelCatalogService struct {
	repo          *repository.ModelCatalogRepo
	summaryRepo   *repository.ModelSummaryRepo
	embeddingRepo *repository.ModelEmbeddingRepo
	embedding     *EmbeddingService
	civitai       *CivitaiService
	llm           *LLMService
	mu            sync.Mutex
	pending       map[int]bool
}

func NewModelCatalogService(repo *repository.ModelCatalogRepo, summaryRepo *repository.ModelSummaryRepo, embeddingRepo *repository.ModelEmbeddingRepo, embedding *EmbeddingService, civitai *CivitaiService, llm *LLMService) *ModelCatalogService {
	return &ModelCatalogService{repo: repo, summaryRepo: summaryRepo, embeddingRepo: embeddingRepo, embedding: embedding, civitai: civitai, llm: llm, pending: make(map[int]bool)}
}

func (s *ModelCatalogService) Search(ctx context.Context, query, modelType, baseModel string, limit int) ([]dto.ModelCatalogItem, error) {
	if limit <= 0 || limit > 10 {
		limit = 5
	}
	query = strings.TrimSpace(query)
	local, localErr := s.repo.Search(query, modelType, baseModel, limit*2)
	if localErr != nil {
		local = nil
	}
	items := make(map[int]dto.ModelCatalogItem)
	for _, entry := range local {
		items[entry.CivitaiModelID] = s.itemFromCatalog(entry)
	}
	if query != "" || len(local) < limit {
		result, err := s.civitai.SearchModels(ModelSearchParams{Query: query, Type: modelType, Limit: limit * 2})
		if err == nil {
			for _, model := range result.Items {
				entry := fromCivitaiModel(model)
				if entry.CivitaiModelID == 0 {
					continue
				}
				if modelType != "" && !strings.EqualFold(entry.Type, modelType) {
					continue
				}
				if baseModel != "" && !strings.EqualFold(entry.BaseModel, baseModel) {
					continue
				}
				if err := s.repo.Upsert(&entry); err == nil {
					if stored, getErr := s.repo.Get(entry.CivitaiModelID); getErr == nil {
						items[entry.CivitaiModelID] = s.itemFromCatalog(*stored)
					} else {
						items[entry.CivitaiModelID] = s.itemFromCatalog(entry)
					}
				} else {
					items[entry.CivitaiModelID] = s.itemFromCatalog(entry)
				}
			}
		} else if len(items) == 0 {
			return nil, err
		}
	}
	ids := make([]int, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	summaries, _ := s.summaryRepo.FindByModelIDs(ids)
	for id, summary := range summaries {
		item := items[id]
		if item.Summary == "" && summary.Status == "completed" {
			item.Summary = strings.TrimSpace(summary.SummaryText)
			if item.Summary == "" {
				item.Summary = strings.TrimSpace(summary.SummaryTextEn)
			}
		}
		items[id] = item
	}
	result := make([]dto.ModelCatalogItem, 0, len(items))
	for _, item := range items {
		if item.Summary == "" {
			item.Summary = truncate(item.Description, 500)
			s.queueSummary(item.CivitaiModelID, item.Description)
		}
		result = append(result, item)
	}
	s.applySemantic(ctx, query, result)
	sort.SliceStable(result, func(i, j int) bool {
		return popularity(result[i])+result[i].Score*0.45 > popularity(result[j])+result[j].Score*0.45
	})
	if len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (s *ModelCatalogService) Get(ctx context.Context, modelID int) (*dto.ModelCatalogItem, error) {
	entry, err := s.repo.Get(modelID)
	if err != nil || entry.Name == "" {
		remote, remoteErr := s.civitai.GetModel(int64(modelID))
		if remoteErr != nil {
			return nil, remoteErr
		}
		converted := fromCivitaiModel(*remote)
		_ = s.repo.Upsert(&converted)
		entry = &converted
	}
	item := s.itemFromCatalog(*entry)
	if summary, summaryErr := s.summaryRepo.FindAnyByModelID(modelID); summaryErr == nil && summary.Status == "completed" {
		item.Summary = strings.TrimSpace(summary.SummaryText)
		if item.Summary == "" {
			item.Summary = strings.TrimSpace(summary.SummaryTextEn)
		}
	}
	if item.Summary == "" {
		item.Summary = truncate(item.Description, 500)
		s.queueSummary(modelID, item.Description)
	}
	return &item, nil
}

func (s *ModelCatalogService) itemFromCatalog(entry model.ModelCatalog) dto.ModelCatalogItem {
	summary := ""
	if entry.SummaryStatus == "completed" {
		summary = strings.TrimSpace(entry.SummaryZh)
		if summary == "" {
			summary = strings.TrimSpace(entry.SummaryEn)
		}
	}
	return dto.ModelCatalogItem{
		CivitaiModelID: entry.CivitaiModelID,
		Name:           entry.Name,
		Type:           entry.Type,
		BaseModel:      entry.BaseModel,
		Description:    entry.Description,
		Summary:        summary,
		Tags:           decodeStrings(entry.Tags),
		TriggerWords:   decodeStrings(entry.TriggerWords),
		DownloadCount:  entry.DownloadCount,
		ThumbsUp:       entry.ThumbsUp,
		ThumbsDown:     entry.ThumbsDown,
		CommentCount:   entry.CommentCount,
		NSFW:           entry.NSFW,
		FileName:       entry.FileName,
		DownloadURL:    entry.DownloadURL,
	}
}

func fromCivitaiModel(source CivitaiModel) model.ModelCatalog {
	var version CivitaiModelVersion
	if len(source.Versions) > 0 {
		version = source.Versions[0]
	}
	var file CivitaiModelFile
	for _, candidate := range version.Files {
		if candidate.Primary {
			file = candidate
			break
		}
	}
	if file.ID == 0 && len(version.Files) > 0 {
		file = version.Files[0]
	}
	return model.ModelCatalog{
		CivitaiModelID:   source.ID,
		CivitaiVersionID: version.ID,
		CivitaiFileID:    file.ID,
		Name:             source.Name,
		Type:             source.Type,
		Description:      truncate(source.Description, 4000),
		BaseModel:        version.BaseModel,
		Tags:             encodeStrings(source.Tags),
		TriggerWords:     encodeStrings(version.TrainedWords),
		DownloadCount:    source.Stats.DownloadCount,
		ThumbsUp:         source.Stats.ThumbsUpCount,
		ThumbsDown:       source.Stats.ThumbsDownCount,
		CommentCount:     source.Stats.CommentCount,
		NSFW:             source.NSFW,
		FileName:         file.Name,
		DownloadURL:      file.DownloadURL,
	}
}

func (s *ModelCatalogService) queueSummary(modelID int, description string) {
	if modelID <= 0 || strings.TrimSpace(description) == "" || s.llm == nil || !s.llm.Configured() {
		return
	}
	s.mu.Lock()
	if s.pending[modelID] {
		s.mu.Unlock()
		return
	}
	if entry, err := s.repo.Get(modelID); err == nil && (entry.SummaryStatus == "pending" || entry.SummaryStatus == "completed") {
		s.mu.Unlock()
		return
	}
	s.pending[modelID] = true
	s.mu.Unlock()
	go func() {
		defer func() {
			s.mu.Lock()
			delete(s.pending, modelID)
			s.mu.Unlock()
		}()
		_ = s.repo.SaveSummary(modelID, "", "pending")
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		system := s.llm.SummaryPrompt()
		if system == "" {
			system = "Summarize this Civitai model for use in ComfyUI workflows. Include type, base model, style, use cases, recommended LoRA weight, and trigger words when present."
		}
		text, err := s.llm.Complete(ctx, []ChatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: description},
		}, s.llm.SummaryModel())
		if err != nil || strings.TrimSpace(text) == "" {
			if err != nil {
				log.Printf("[catalog] summary model %d failed: %v", modelID, err)
			}
			_ = s.repo.SaveSummary(modelID, "", "failed")
			return
		}
		_ = s.repo.SaveSummary(modelID, text, "completed")
		s.indexSummary(ctx, modelID, text)
	}()
}

func (s *ModelCatalogService) indexSummary(ctx context.Context, modelID int, text string) {
	if s.embedding == nil || s.embeddingRepo == nil || !s.embedding.Configured() || strings.TrimSpace(text) == "" {
		return
	}
	vectors, err := s.embedding.Embed(ctx, []string{text})
	if err != nil || len(vectors) != 1 {
		return
	}
	encoded, _ := json.Marshal(vectors[0])
	hash := sha256.Sum256([]byte(text))
	_ = s.embeddingRepo.Upsert(&model.ModelEmbedding{
		CivitaiModelID: modelID,
		EmbeddingModel: s.embedding.Model(),
		Vector:         string(encoded),
		ContentHash:    fmt.Sprintf("%x", hash),
	})
}

func (s *ModelCatalogService) applySemantic(ctx context.Context, query string, items []dto.ModelCatalogItem) {
	if strings.TrimSpace(query) == "" || s.embedding == nil || s.embeddingRepo == nil || !s.embedding.Configured() || len(items) == 0 {
		return
	}
	ids := make([]int, len(items))
	for i, item := range items {
		ids[i] = item.CivitaiModelID
	}
	vectors, err := s.embeddingRepo.GetMany(ids)
	if err != nil || len(vectors) == 0 {
		return
	}
	queryVectors, err := s.embedding.Embed(ctx, []string{query})
	if err != nil || len(queryVectors) != 1 {
		return
	}
	for i := range items {
		if vector, ok := vectors[items[i].CivitaiModelID]; ok {
			items[i].Score = cosine(queryVectors[0], vector)
		}
	}
}

func popularity(item dto.ModelCatalogItem) float64 {
	up := float64(item.ThumbsUp) + 1
	down := float64(item.ThumbsDown) + 1
	ratio := up / (up + down)
	return math.Log1p(float64(item.DownloadCount))*0.55 + ratio*0.25 + math.Log1p(float64(item.CommentCount))*0.10
}

func truncate(value string, limit int) string {
	value = strings.TrimSpace(value)
	if limit <= 0 {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

func encodeStrings(values []string) string {
	encoded, _ := json.Marshal(values)
	return string(encoded)
}

func decodeStrings(value string) []string {
	var values []string
	_ = json.Unmarshal([]byte(value), &values)
	return values
}
