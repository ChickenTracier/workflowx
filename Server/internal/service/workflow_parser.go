package service

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
)

type ComfyNode struct {
	Inputs    map[string]interface{} `json:"inputs"`
	ClassType string                 `json:"class_type"`
	Meta      map[string]interface{} `json:"_meta"`
}

type ComfyWorkflow map[string]ComfyNode

type ExtractedModel struct {
	NodeID    string
	ModelName string
	ModelType string
	NodeType string
}

var modelNodeTypes = map[string]string{
	"CheckpointLoaderSimple":   "Checkpoint",
	"CheckpointLoader":         "Checkpoint",
	"LoraLoader":               "LoRA",
	"LoraLoaderModelOnly":      "LoRA",
	"VAELoader":                "VAE",
	"ControlNetLoader":         "ControlNet",
	"UpscaleModelLoader":       "Upscaler",
	"CLIPLoader":               "TextualInversion",
	"CLIPVisionLoader":         "CLIP",
	"StyleModelLoader":         "Style",
	"unCLIPCheckpointLoader":   "Checkpoint",
	"GLIGENLoader":             "GLIGEN",
	"HypernetworkLoader":       "Hypernetwork",
	"DiffControlNetLoader":     "ControlNet",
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
		modelType, ok := modelNodeTypes[node.ClassType]
		if !ok {
			continue
		}

		var modelName string
		if name, ok := node.Inputs["ckpt_name"]; ok {
			modelName = fmt.Sprintf("%v", name)
		}
		if modelName == "" {
			if name, ok := node.Inputs["lora_name"]; ok {
				modelName = fmt.Sprintf("%v", name)
			}
		}
		if modelName == "" {
			if name, ok := node.Inputs["vae_name"]; ok {
				modelName = fmt.Sprintf("%v", name)
			}
		}
		if modelName == "" {
			if name, ok := node.Inputs["control_net_name"]; ok {
				modelName = fmt.Sprintf("%v", name)
			}
		}
		if modelName == "" {
			if name, ok := node.Inputs["model_name"]; ok {
				modelName = fmt.Sprintf("%v", name)
			}
		}
		if modelName == "" {
			if name, ok := node.Inputs["clip_name"]; ok {
				modelName = fmt.Sprintf("%v", name)
			}
		}

		if modelName != "" {
			models = append(models, ExtractedModel{
				NodeID:    nodeID,
				ModelName: modelName,
				ModelType: modelType,
				NodeType: node.ClassType,
			})
		}
	}

	return models, nil
}

func ExtractCivitaiModelID(input interface{}) (int, error) {
	str := fmt.Sprintf("%v", input)
	match := civitaiURLPattern.FindStringSubmatch(str)
	if len(match) > 1 {
		return strconv.Atoi(match[1])
	}
	return 0, fmt.Errorf("no civitai model id found")
}
