package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"wf-server/internal/config"
	"wf-server/internal/dto"
)

type embeddingIndex struct {
	vectors [][]float64
	used    time.Time
}

type EmbeddingService struct {
	baseURL string
	model   string
	apiKey  string
	client  *http.Client
	mu      sync.Mutex
	indexes map[[32]byte]embeddingIndex
}

func (s *EmbeddingService) Configured() bool { return s != nil && s.baseURL != "" }
func (s *EmbeddingService) Error() string {
	if s == nil || s.baseURL != "" {
		return ""
	}
	return "Embedding API is not configured"
}
func (s *EmbeddingService) Model() string {
	if s == nil {
		return ""
	}
	return s.model
}

func NewEmbeddingService(cfg config.ComfyGPTConfig) *EmbeddingService {
	baseURL := strings.TrimRight(cfg.EmbeddingBaseURL, "/")
	model := cfg.EmbeddingModel
	if model == "" {
		model = "text-embedding-3-small"
	}
	timeout := cfg.EmbeddingTimeout
	if timeout <= 0 {
		timeout = 120
	}
	return &EmbeddingService{baseURL: baseURL, model: model, apiKey: cfg.EmbeddingAPIKey, client: &http.Client{Timeout: time.Duration(timeout) * time.Second}, indexes: make(map[[32]byte]embeddingIndex)}
}

func embeddingEndpoint(baseURL string) string {
	baseURL = strings.TrimRight(baseURL, "/")
	if strings.HasSuffix(baseURL, "/embeddings") {
		return baseURL
	}
	if strings.HasSuffix(baseURL, "/v1") {
		return baseURL + "/embeddings"
	}
	return baseURL + "/v1/embeddings"
}

func (s *EmbeddingService) Embed(ctx context.Context, texts []string) ([][]float64, error) {
	if s.baseURL == "" {
		return nil, fmt.Errorf("Embedding API is not configured")
	}
	body, err := json.Marshal(map[string]any{"model": s.model, "input": texts})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, embeddingEndpoint(s.baseURL), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+s.apiKey)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Embedding API: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("Embedding API returned %d: %s", resp.StatusCode, data)
	}
	var result struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(&result); err != nil {
		return nil, err
	}
	embeddings := make([][]float64, len(texts))
	for _, item := range result.Data {
		if item.Index < 0 || item.Index >= len(texts) || embeddings[item.Index] != nil {
			return nil, fmt.Errorf("Invalid embedding index")
		}
		embeddings[item.Index] = item.Embedding
	}
	if len(embeddings) != len(texts) {
		return nil, fmt.Errorf("Embedding count does not match input count")
	}
	for _, vector := range embeddings {
		if len(vector) == 0 || len(vector) > 8192 || len(vector) != len(embeddings[0]) {
			return nil, fmt.Errorf("Embedding API returned an empty vector")
		}
		for _, value := range vector {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				return nil, fmt.Errorf("Embedding API returned a non-finite value")
			}
		}
	}
	return embeddings, nil
}

func cosine(a, b []float64) float64 {
	if len(a) != len(b) {
		return -1
	}
	var dot, aa, bb float64
	for i, value := range a {
		dot += value * b[i]
		aa += value * value
		bb += b[i] * b[i]
	}
	if aa == 0 || bb == 0 {
		return -1
	}
	return dot / math.Sqrt(aa*bb)
}

func (s *EmbeddingService) Retrieve(ctx context.Context, query string, catalog map[string]dto.ComfyNodeDefinition, prompt map[string]dto.ComfyPromptNode) (map[string]dto.ComfyNodeDefinition, error) {
	names := make([]string, 0, len(catalog))
	for name := range catalog {
		names = append(names, name)
	}
	sort.Strings(names)
	texts := make([]string, len(names))
	for i, name := range names {
		def := catalog[name]
		ports := []string{}
		for _, section := range []string{"required", "optional"} {
			for port := range def.Input[section] {
				ports = append(ports, port)
			}
		}
		sort.Strings(ports)
		texts[i] = name + " " + def.DisplayName + " " + def.Description + " inputs: " + strings.Join(ports, ",") + " outputs: " + strings.Join(def.Output, ",")
	}
	encoded, _ := json.Marshal(texts)
	key := sha256.Sum256(encoded)
	s.mu.Lock()
	index, cached := s.indexes[key]
	if cached {
		index.used = time.Now()
		s.indexes[key] = index
	}
	s.mu.Unlock()
	if !cached {
		for start := 0; start < len(texts); start += 64 {
			end := min(start+64, len(texts))
			vectors, err := s.Embed(ctx, texts[start:end])
			if err != nil {
				return nil, err
			}
			index.vectors = append(index.vectors, vectors...)
		}
		index.used = time.Now()
		s.mu.Lock()
		if len(s.indexes) >= 8 {
			var oldest [32]byte
			var used time.Time
			for hash, cached := range s.indexes {
				if used.IsZero() || cached.used.Before(used) {
					oldest, used = hash, cached.used
				}
			}
			delete(s.indexes, oldest)
		}
		s.indexes[key] = index
		s.mu.Unlock()
	}
	queryVectors, err := s.Embed(ctx, []string{query})
	if err != nil {
		return nil, err
	}
	type match struct {
		name  string
		score float64
	}
	matches := make([]match, len(names))
	for i, name := range names {
		matches[i] = match{name, cosine(queryVectors[0], index.vectors[i])}
	}
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
	selected := map[string]dto.ComfyNodeDefinition{}
	for _, candidate := range matches[:min(len(matches), 16)] {
		selected[candidate.name] = catalog[candidate.name]
	}
	for _, node := range prompt {
		if def, ok := catalog[node.ClassType]; ok {
			selected[node.ClassType] = def
		}
	}
	for _, name := range []string{"CheckpointLoaderSimple", "CLIPTextEncode", "KSampler", "VAEDecode", "SaveImage", "EmptyLatentImage", "LoraLoader"} {
		if def, ok := catalog[name]; ok {
			selected[name] = def
		}
	}
	return selected, nil
}
