package service

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type ComfyNode struct {
	Inputs    map[string]interface{} `json:"inputs"`
	ClassType string                 `json:"class_type"`
	Meta      map[string]interface{} `json:"_meta"`
	Type      string                 `json:"type"`
	WidgetsValues []interface{}      `json:"widgets_values"`
}

type ComfyWorkflow map[string]ComfyNode

type ExtractedModel struct {
	NodeID    string
	ModelName string
	ModelType string
	NodeType  string
}

var modelNodeTypes = map[string]string{
	"CheckpointLoaderSimple": "Checkpoint",
	"CheckpointLoader":       "Checkpoint",
	"LoraLoader":             "LoRA",
	"LoraLoaderModelOnly":    "LoRA",
	"VAELoader":              "VAE",
	"ControlNetLoader":       "ControlNet",
	"UpscaleModelLoader":     "Upscaler",
	"CLIPLoader":             "TextualInversion",
	"CLIPVisionLoader":       "CLIP",
	"StyleModelLoader":       "Style",
	"unCLIPCheckpointLoader": "Checkpoint",
	"GLIGENLoader":           "GLIGEN",
	"HypernetworkLoader":     "Hypernetwork",
	"DiffControlNetLoader":   "ControlNet",
}

var civitaiURLPattern = regexp.MustCompile(`civitai\.com/models/(\d+)`)

func ParseWorkflowModels(workflowJSON string) ([]ExtractedModel, error) {
	if workflowJSON == "" {
		return nil, nil
	}

	var workflow ComfyWorkflow
	if err := json.Unmarshal([]byte(workflowJSON), &workflow); err != nil {
		return nil, fmt.Errorf("parse workflow json: %w", err)
	}

	var models []ExtractedModel
	for nodeID, node := range workflow {
		nodeType := node.ClassType
		if nodeType == "" {
			nodeType = node.Type
		}
		modelType, ok := modelNodeTypes[nodeType]
		if !ok {
			continue
		}

		modelName := tryGUIFormat(node, nodeType)
		if modelName == "" {
			modelName = tryAPIFormat(node, nodeType)
		}
		if modelName == "" {
			continue
		}

		if strings.TrimSpace(modelName) == "" || strings.ToLower(modelName) == "none" {
			continue
		}

		models = append(models, ExtractedModel{
			NodeID:    nodeID,
			ModelName: modelName,
			ModelType: modelType,
			NodeType:  nodeType,
		})
	}

	return models, nil
}

func tryGUIFormat(node ComfyNode, nodeType string) string {
	keyMap := map[string]string{
		"CheckpointLoaderSimple": "ckpt_name",
		"CheckpointLoader":       "ckpt_name",
		"LoraLoader":             "lora_name",
		"LoraLoaderModelOnly":    "lora_name",
		"VAELoader":              "vae_name",
		"ControlNetLoader":       "control_net_name",
		"UpscaleModelLoader":     "model_name",
		"CLIPLoader":             "clip_name",
		"CLIPVisionLoader":       "clip_name",
		"StyleModelLoader":       "style_model_name",
	}
	key := keyMap[nodeType]
	if key == "" {
		key = "model_name"
	}
	if name, ok := node.Inputs[key]; ok {
		return fmt.Sprintf("%v", name)
	}
	return ""
}

func tryAPIFormat(node ComfyNode, nodeType string) string {
	if len(node.WidgetsValues) == 0 {
		return ""
	}
	idxMap := map[string]int{
		"CheckpointLoaderSimple": 0,
		"CheckpointLoader":       0,
		"LoraLoader":             0,
		"LoraLoaderModelOnly":    0,
		"VAELoader":              0,
		"ControlNetLoader":       0,
		"UpscaleModelLoader":     0,
		"CLIPLoader":             0,
		"CLIPVisionLoader":       0,
		"StyleModelLoader":       0,
	}
	idx := idxMap[nodeType]
	if idx >= len(node.WidgetsValues) {
		return ""
	}
	name := fmt.Sprintf("%v", node.WidgetsValues[idx])
	if strings.HasSuffix(strings.ToLower(name), ".safetensors") {
		name = strings.TrimSuffix(name, ".safetensors")
	}
	return name
}

func ExtractCivitaiModelID(input interface{}) (int, error) {
	str := fmt.Sprintf("%v", input)
	match := civitaiURLPattern.FindStringSubmatch(str)
	if len(match) > 1 {
		return strconv.Atoi(match[1])
	}
	return 0, fmt.Errorf("no civitai model id found")
}
