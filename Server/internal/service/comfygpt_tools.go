package service

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"wf-server/internal/dto"
)

type InstalledModel struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	NodeType  string `json:"node_type"`
	InputName string `json:"input_name"`
}

type ComfyGPTTools struct {
	catalog   *ModelCatalogService
	installed []InstalledModel
}

func NewComfyGPTTools(catalog *ModelCatalogService, requestCatalog map[string]dto.ComfyNodeDefinition) *ComfyGPTTools {
	return &ComfyGPTTools{catalog: catalog, installed: installedModels(requestCatalog)}
}

var loaderInputs = map[string]string{
	"CheckpointLoaderSimple": "ckpt_name",
	"CheckpointLoader":       "ckpt_name",
	"LoraLoader":             "lora_name",
	"LoraLoaderModelOnly":    "lora_name",
	"VAELoader":              "vae_name",
	"ControlNetLoader":       "control_net_name",
	"CLIPLoader":             "clip_name",
	"UNETLoader":             "unet_name",
	"UpscaleModelLoader":     "model_name",
	"StyleModelLoader":       "style_model_name",
}

func installedModels(catalog map[string]dto.ComfyNodeDefinition) []InstalledModel {
	seen := map[string]bool{}
	var result []InstalledModel
	for nodeType, inputName := range loaderInputs {
		def, ok := catalog[nodeType]
		if !ok {
			continue
		}
		raw := def.Input["required"][inputName]
		var spec []json.RawMessage
		if len(raw) == 0 || json.Unmarshal(raw, &spec) != nil || len(spec) == 0 {
			continue
		}
		var choices []any
		if len(spec) > 0 {
			_ = json.Unmarshal(spec[0], &choices)
		}
		if len(choices) == 0 && len(spec) > 1 {
			var options struct {
				Options []any `json:"options"`
			}
			_ = json.Unmarshal(spec[1], &options)
			choices = options.Options
		}
		for _, choice := range choices {
			name, ok := choice.(string)
			if !ok || name == "" {
				continue
			}
			key := nodeType + "\x00" + name
			if seen[key] {
				continue
			}
			seen[key] = true
			result = append(result, InstalledModel{Name: name, Type: modelTypeForNode(nodeType), NodeType: nodeType, InputName: inputName})
		}
	}
	return result
}

func modelTypeForNode(nodeType string) string {
	switch {
	case strings.Contains(nodeType, "Lora"):
		return "LORA"
	case strings.Contains(nodeType, "Checkpoint"):
		return "Checkpoint"
	case strings.Contains(nodeType, "VAE"):
		return "VAE"
	case strings.Contains(nodeType, "ControlNet"):
		return "ControlNet"
	case strings.Contains(nodeType, "Upscale"):
		return "Upscale"
	default:
		return "Model"
	}
}

func (t *ComfyGPTTools) Definitions() []ToolDefinition {
	return []ToolDefinition{
		{Type: "function", Function: ToolFunctionDefinition{
			Name:        "search_models",
			Description: "Search Civitai and cached AI summaries for checkpoints, LoRAs, VAEs, and other models. Installed models are preferred but not required; declare any uninstalled model you use in missing_models.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query":          map[string]any{"type": "string", "description": "Style, subject, model name, or capability"},
					"type":           map[string]any{"type": "string", "description": "Checkpoint, LORA, VAE, ControlNet, or Upscale"},
					"base_model":     map[string]any{"type": "string", "description": "SD1.5, SDXL, Pony, Illustrious, Flux, etc."},
					"installed_only": map[string]any{"type": "boolean", "description": "Only return models installed in the connected ComfyUI"},
					"limit":          map[string]any{"type": "integer", "minimum": 1, "maximum": 8},
				},
				"required": []string{"query"},
			},
		}},
		{Type: "function", Function: ToolFunctionDefinition{
			Name:        "get_model",
			Description: "Get full metadata, summary, trigger words, files, and installation status for a Civitai model.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"model_id": map[string]any{"type": "integer"},
				},
				"required": []string{"model_id"},
			},
		}},
		{Type: "function", Function: ToolFunctionDefinition{
			Name:        "list_installed_models",
			Description: "List exact model filenames installed in the connected ComfyUI.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"type":  map[string]any{"type": "string"},
					"query": map[string]any{"type": "string"},
				},
			},
		}},
		{Type: "function", Function: ToolFunctionDefinition{
			Name:        "resolve_model_file",
			Description: "Resolve a Civitai model to an exact installed ComfyUI filename when available.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"model_id": map[string]any{"type": "integer"},
				},
				"required": []string{"model_id"},
			},
		}},
	}
}

func (t *ComfyGPTTools) Execute(ctx context.Context, name, arguments string) (any, error) {
	switch name {
	case "search_models":
		var args struct {
			Query         string `json:"query"`
			Type          string `json:"type"`
			BaseModel     string `json:"base_model"`
			InstalledOnly bool   `json:"installed_only"`
			Limit         int    `json:"limit"`
		}
		if err := json.Unmarshal([]byte(arguments), &args); err != nil {
			return nil, err
		}
		items, err := t.catalog.Search(ctx, args.Query, args.Type, args.BaseModel, args.Limit)
		if err != nil {
			return nil, err
		}
		result := make([]dto.ModelCatalogItem, 0, len(items))
		for _, item := range items {
			item = t.enrich(item)
			if args.InstalledOnly && !item.Installed {
				continue
			}
			result = append(result, item)
		}
		return map[string]any{"models": result}, nil
	case "get_model":
		var args struct {
			ModelID int `json:"model_id"`
		}
		if err := json.Unmarshal([]byte(arguments), &args); err != nil {
			return nil, err
		}
		item, err := t.catalog.Get(ctx, args.ModelID)
		if err != nil {
			return nil, err
		}
		return t.enrich(*item), nil
	case "list_installed_models":
		var args struct {
			Type  string `json:"type"`
			Query string `json:"query"`
		}
		_ = json.Unmarshal([]byte(arguments), &args)
		query := strings.ToLower(strings.TrimSpace(args.Query))
		var result []InstalledModel
		for _, item := range t.installed {
			if args.Type != "" && !strings.EqualFold(item.Type, args.Type) {
				continue
			}
			if query != "" && !strings.Contains(strings.ToLower(item.Name), query) {
				continue
			}
			result = append(result, item)
			if len(result) >= 80 {
				break
			}
		}
		return map[string]any{"models": result}, nil
	case "resolve_model_file":
		var args struct {
			ModelID int `json:"model_id"`
		}
		if err := json.Unmarshal([]byte(arguments), &args); err != nil {
			return nil, err
		}
		item, err := t.catalog.Get(ctx, args.ModelID)
		if err != nil {
			return nil, err
		}
		enriched := t.enrich(*item)
		if !enriched.Installed {
			return map[string]any{"installed": false, "model": enriched}, nil
		}
		return map[string]any{"installed": true, "model": enriched}, nil
	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}

func (t *ComfyGPTTools) enrich(item dto.ModelCatalogItem) dto.ModelCatalogItem {
	for _, installed := range t.installed {
		if sameModelFile(item.FileName, installed.Name) {
			item.Installed = true
			item.InstalledName = installed.Name
			return item
		}
	}
	return item
}

func sameModelFile(wanted, installed string) bool {
	wanted = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(wanted), "\\", "/"))
	installed = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(installed), "\\", "/"))
	if wanted == "" || installed == "" {
		return false
	}
	if wanted == installed || filepath.Base(wanted) == filepath.Base(installed) {
		return true
	}
	return filepath.Base(wanted) == installedBaseName(installed)
}

// installedBaseName strips the downloader's "<file_id>-" install prefix.
func installedBaseName(name string) string {
	base := filepath.Base(name)
	index := strings.IndexByte(base, '-')
	if index <= 0 {
		return base
	}
	if _, err := strconv.ParseInt(base[:index], 10, 64); err != nil {
		return base
	}
	return base[index+1:]
}
