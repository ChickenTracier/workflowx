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
	// Checkpoints
	"CheckpointLoaderSimple": "Checkpoint",
	"CheckpointLoader":       "Checkpoint",
	"unCLIPCheckpointLoader": "Checkpoint",
	"Load Checkpoint":        "Checkpoint",
	"Checkpoint Loader (Simple)": "Checkpoint",

	// LoRA
	"LoraLoader":          "LoRA",
	"LoraLoaderModelOnly": "LoRA",
	"LoRALoader":          "LoRA",
	"Lora Loader":         "LoRA",

	// VAE
	"VAELoader": "VAE",
	"VAE Loader": "VAE",

	// ControlNet
	"ControlNetLoader":         "ControlNet",
	"DiffControlNetLoader":     "ControlNet",
	"ControlNetLoaderAdvanced": "ControlNet",
	"ControlNetApply":          "ControlNet",
	"ControlNetApplyAdvanced":  "ControlNet",

	// Upscale
	"UpscaleModelLoader": "Upscaler",

	// CLIP / Dual CLIP
	"CLIPLoader":      "TextualInversion",
	"CLIPVisionLoader": "CLIP",
	"DualCLIPLoader":   "CLIP",

	// IP-Adapter
	"IPAdapterModelLoader":   "IPAdapter",
	"IPAdapterUnifiedLoader": "IPAdapter",

	// UNET / DiT
	"UNETLoader":   "UNET",
	"UNET Loader":  "UNET",

	// Other
	"StyleModelLoader":   "Style",
	"GLIGENLoader":       "GLIGEN",
	"HypernetworkLoader": "Hypernetwork",
	"PhotoMakerLoader":   "PhotoMaker",
	"InstantIDModelLoader": "InstantID",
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
		"CheckpointLoaderSimple":   "ckpt_name",
		"CheckpointLoader":         "ckpt_name",
		"unCLIPCheckpointLoader":   "ckpt_name",
		"Load Checkpoint":          "ckpt_name",
		"Checkpoint Loader (Simple)": "ckpt_name",

		"LoraLoader":           "lora_name",
		"LoraLoaderModelOnly":  "lora_name",
		"LoRALoader":           "lora_name",
		"Lora Loader":          "lora_name",

		"VAELoader":   "vae_name",
		"VAE Loader":  "vae_name",

		"ControlNetLoader":         "control_net_name",
		"DiffControlNetLoader":     "control_net_name",
		"ControlNetLoaderAdvanced": "control_net_name",
		"ControlNetApply":          "control_net_name",
		"ControlNetApplyAdvanced":  "control_net_name",

		"UpscaleModelLoader": "model_name",

		"CLIPLoader":      "clip_name",
		"CLIPVisionLoader": "clip_name",
		"DualCLIPLoader":   "clip_name",

		"IPAdapterModelLoader":   "model_name",
		"IPAdapterUnifiedLoader": "model_name",

		"UNETLoader":  "model_name",
		"UNET Loader": "model_name",

		"StyleModelLoader":   "style_model_name",
		"GLIGENLoader":       "model_name",
		"HypernetworkLoader": "model_name",
		"PhotoMakerLoader":   "model_name",
		"InstantIDModelLoader": "model_name",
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
		"CheckpointLoaderSimple":   0,
		"CheckpointLoader":         0,
		"unCLIPCheckpointLoader":   0,
		"Load Checkpoint":          0,
		"Checkpoint Loader (Simple)": 0,

		"LoraLoader":          0,
		"LoraLoaderModelOnly": 0,
		"LoRALoader":          0,
		"Lora Loader":         0,

		"VAELoader":  0,
		"VAE Loader": 0,

		"ControlNetLoader":         0,
		"DiffControlNetLoader":     0,
		"ControlNetLoaderAdvanced": 0,
		"ControlNetApply":          0,
		"ControlNetApplyAdvanced":  0,

		"UpscaleModelLoader": 0,

		"CLIPLoader":      0,
		"CLIPVisionLoader": 0,
		"DualCLIPLoader":   0,

		"IPAdapterModelLoader":   0,
		"IPAdapterUnifiedLoader": 0,

		"UNETLoader":  0,
		"UNET Loader": 0,

		"StyleModelLoader":   0,
		"GLIGENLoader":       0,
		"HypernetworkLoader": 0,
		"PhotoMakerLoader":   0,
		"InstantIDModelLoader": 0,
	}
	idx, ok := idxMap[nodeType]
	if !ok {
		idx = 0
	}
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
